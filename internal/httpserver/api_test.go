package httpserver

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
)

// Every private contract route remains inert until business/auth implementation.
// An arbitrary installation ID or cookie cannot unlock stored tenant data.
func TestContractStubs(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000001"
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/v1/auth/login", `{"apiKey":"synthetic-not-a-provider-key"}`},
		{"POST", "/v1/auth/logout", ""},
		{"GET", "/v1/me", ""},
		{"GET", "/v1/installations", ""},
		{"GET", "/v1/installations/" + id + "/live/events", ""},
		{"GET", "/v1/installations/" + id + "/series?period=day&date=2026-11-30&channels=pv,house", ""},
		{"GET", "/v1/installations/" + id + "/kpis?period=day&date=2026-11-30&ids=E01,E02", ""},
		{"GET", "/v1/kpis/definitions", ""},
		{"GET", "/v1/installations/" + id + "/settings", ""},
		{"PUT", "/v1/installations/" + id + "/settings", `{"name":"Synthetic","thresholds":[]}`},
		{"GET", "/v1/installations/" + id + "/tariffs", ""},
		{"PUT", "/v1/installations/" + id + "/tariffs", `{"timezone":"Europe/Berlin","tariffs":[]}`},
		{"GET", "/v1/preferences", ""},
		{"PUT", "/v1/preferences", `{"language":"de","theme":"system","displayMode":"simple","homeLayout":[]}`},
		{"GET", "/v1/sync-consent", ""},
		{"PUT", "/v1/sync-consent", `{"enabled":false}`},
		{"GET", "/v1/sync-status", ""},
		{"POST", "/v1/export", ""},
		{"GET", "/v1/export/" + id, ""},
		{"DELETE", "/v1/account", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			h := New(fstest.MapFS{}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), true)
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-CSRF-Protection", "1")
			r.Header.Set("Cookie", "__Host-energy_session=synthetic-foreign-session")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 501 {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			assertAPIError(t, w, gen.ErrorCodeNotImplemented)
		})
	}
}

func TestContractTransportErrors(t *testing.T) {
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/v1/auth/login", `{"apiKey": "private-synthetic-input",`},
		{"GET", "/v1/installations/not-a-uuid/settings", ""},
		{"GET", "/v1/installations/00000000-0000-4000-8000-000000000001/series", ""},
		{"PUT", "/v1/preferences", `{"language":42}`},
	} {
		t.Run(tc.path+tc.body, func(t *testing.T) {
			h := New(fstest.MapFS{}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), false)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.Header.Set("X-CSRF-Protection", "1")
			h.ServeHTTP(w, r)
			if w.Code != 400 {
				t.Fatalf("status=%d", w.Code)
			}
			assertAPIError(t, w, gen.ErrorCodeInvalidRequest)
			if strings.Contains(w.Body.String(), "private-synthetic-input") {
				t.Fatal("request input leaked")
			}
		})
	}
}

func assertAPIError(t *testing.T, w *httptest.ResponseRecorder, code gen.ErrorCode) {
	t.Helper()
	var body gen.Error
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != code || body.RequestId == "" || body.RequestId != w.Header().Get("X-Request-ID") {
		t.Fatalf("unexpected error: %+v", body)
	}
	if w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Fatal("private error headers", w.Header())
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &fields); err != nil || len(fields) != 2 {
		t.Fatal("error exposes unexpected fields", w.Body.String())
	}
}
