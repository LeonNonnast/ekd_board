package auth

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	"github.com/LeonNonnast/ekd_board/internal/httpserver"
	"github.com/LeonNonnast/ekd_board/internal/live"
)

func TestLiveSSEAuthLogoutForeignScopeAndRefresh(t *testing.T) {
	for _, scenario := range []string{"logout", "shutdown", "retained-scope"} {
		t.Run(scenario, func(t *testing.T) {
			h := setup(t)
			streams := live.New()
			defer streams.Close()
			h.s.OnRevoke(streams.Revoke)
			handler := httpserver.New(fstest.MapFS{}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), true, h.s.Middleware, streams.Middleware(h.s.LiveGrant))
			cookie := mustCookie(t, h.login(testKey("both"), nil, false))
			other := mustCookie(t, h.login(testKey("other"), nil, false))
			list := h.request("GET", "/v1/installations", "", cookie)
			var ids []gen.Installation
			if err := json.Unmarshal(list.Body.Bytes(), &ids); err != nil || len(ids) != 2 {
				t.Fatal(list.Body.String())
			}
			session := accountFor(t, h, cookie)
			rows, err := h.s.installations(context.Background(), session)
			if err != nil {
				t.Fatal(err)
			}
			// Select the installation outside the other key's reduced scope.
			installation := ids[0].Id
			for internal, external := range rows {
				if external.String() == a {
					installation = internal
				}
			}
			path := "/v1/installations/" + installation.String() + "/live/events"
			req := httptest.NewRequest("GET", origin+path, nil)
			req.AddCookie(other)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			mustStatus(t, w, 404, "not_found")
			if strings.Contains(w.Header().Get("Content-Type"), "event-stream") {
				t.Fatal("foreign installation opened a stream")
			}
			// Real TLS transport exercises flushing and immediate logout cancellation.
			server := httptest.NewTLSServer(handler)
			defer server.Close()
			client := server.Client()
			client.Timeout = 10 * time.Second
			req, _ = http.NewRequestWithContext(context.Background(), "GET", server.URL+path, nil)
			req.Host = "energy.example.test"
			req.AddCookie(cookie)
			response, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = response.Body.Close() }()
			if response.StatusCode != 200 || response.Header.Get("Content-Type") != "text/event-stream" {
				t.Fatalf("status %d", response.StatusCode)
			}
			reader := bufio.NewReader(response.Body)
			readEvent := func() map[string]any {
				t.Helper()
				for {
					line, e := reader.ReadString('\n')
					if e != nil {
						t.Fatal(e)
					}
					if strings.HasPrefix(line, "data: ") {
						var event map[string]any
						if e = json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &event); e != nil {
							t.Fatal(e)
						}
						return event
					}
				}
			}
			event := readEvent()
			if event["type"] != "snapshot" || event["fetchedAt"] == nil {
				t.Fatalf("first event %+v", event)
			}
			refreshPath := strings.TrimSuffix(path, "events") + "refresh"
			req = httptest.NewRequest("POST", origin+refreshPath, nil)
			req.AddCookie(cookie)
			req.Header.Set("Origin", origin)
			req.Header.Set("X-CSRF-Protection", "1")
			w = httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != 200 || !strings.Contains(w.Body.String(), `"type":"snapshot"`) {
				t.Fatalf("refresh %d %s", w.Code, w.Body.String())
			}
			switch scenario {
			case "logout":
				mustStatus(t, h.request("POST", "/v1/auth/logout", "", cookie), 204, "")
			case "shutdown":
				streams.Stop()
			case "retained-scope":
				session := accountFor(t, h, cookie)
				rows, e := h.s.installations(context.Background(), session)
				if e != nil {
					t.Fatal(e)
				}
				h.scopes[testKey("both")] = []string{rows[installation].String()}
				if _, e = h.db.ExecContext(context.Background(), "UPDATE session SET scope_checked_at=now()-interval '16 minutes' WHERE id_hash=$1", session.IDHash); e != nil {
					t.Fatal(e)
				}
				mustStatus(t, h.request("GET", "/v1/me", "", cookie), 200, "")
			}
			ended := false
			for {
				line, e := reader.ReadString('\n')
				if strings.Contains(line, `"status":"session_ended"`) {
					ended = true
				}
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
			}
			if ended != (scenario == "logout") {
				t.Fatalf("scenario %s session_ended=%v", scenario, ended)
			}

		})
	}
}

func TestLiveGrantChecksReducedScopeAndExpiryBeforeEmission(t *testing.T) {
	for _, scenario := range []string{"reduced", "expired", "budget"} {
		t.Run(scenario, func(t *testing.T) {
			h := setup(t)
			cookie := mustCookie(t, h.login(testKey("both"), nil, false))
			list := h.request("GET", "/v1/installations", "", cookie)
			var ids []gen.Installation
			if err := json.Unmarshal(list.Body.Bytes(), &ids); err != nil || len(ids) != 2 {
				t.Fatal(list.Body.String())
			}
			session := accountFor(t, h, cookie)
			// Use the installation whose external UUID is removed below.
			var id string
			rows, err := h.s.installations(context.Background(), session)
			if err != nil {
				t.Fatal(err)
			}
			for internal, external := range rows {
				if external.String() == b {
					id = internal.String()
				}
			}
			var grant live.Grant
			capture := h.s.Middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				var e error
				grant, e = h.s.LiveGrant(r, id)
				if e != nil {
					t.Error(e)
				}
			}))
			req := httptest.NewRequest("GET", origin+"/v1/installations/"+id+"/live/events", nil)
			req.AddCookie(cookie)
			capture.ServeHTTP(httptest.NewRecorder(), req)
			want := "scope_revoked"
			switch scenario {
			case "expired":
				want = "session_ended"
				_, err = h.db.ExecContext(context.Background(), "UPDATE session SET expires_idle=now()-interval '1 second' WHERE id_hash=$1", session.IDHash)
			case "reduced":
				h.scopes[testKey("both")] = []string{a}
				_, err = h.db.ExecContext(context.Background(), "UPDATE session SET scope_checked_at=now()-interval '16 minutes' WHERE id_hash=$1", session.IDHash)
			case "budget":
				want = "throttled"
				_, err = h.db.ExecContext(context.Background(), "UPDATE session SET scope_checked_at=now()-interval '16 minutes' WHERE id_hash=$1", session.IDHash)
				if err == nil {
					_, err = h.s.budget.Block429(context.Background(), session.AccountID.UUID.String(), time.Now().Add(time.Hour))
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			emitted := false
			err = grant.Check(context.Background(), func() error { emitted = true; return nil })
			failure, ok := err.(*live.AccessError)
			if emitted || !ok || failure.Status != want {
				t.Fatalf("emitted=%v error=%v want=%s", emitted, err, want)
			}
		})
	}
}
