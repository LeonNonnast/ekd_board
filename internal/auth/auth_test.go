package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/httpserver"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/sim"
	"github.com/google/uuid"
)

const origin = "https://energy.example.test"
const a = "00000000-0000-4000-8000-000000000001"
const b = "00000000-0000-4000-8000-000000000002"

func testKey(s string) string { return "v1_" + "1_" + s }

type testProvider struct {
	provider.Provider
	scope []string
	calls *atomic.Int32
}

func (p testProvider) ListInstallations(ctx context.Context, c provider.Conditional) (provider.Installations, error) {
	p.calls.Add(1)
	out, err := p.Provider.ListInstallations(ctx, c)
	if err != nil {
		return out, err
	}
	out.Items = nil
	for _, id := range p.scope {
		out.Items = append(out.Items, provider.Installation{ID: id})
	}
	return out, nil
}

type harness struct {
	s      *Service
	db     *sql.DB
	h      http.Handler
	logs   *bytes.Buffer
	calls  atomic.Int32
	peer   atomic.Uint32
	scopes map[string][]string
	sim    provider.Provider
}

func setup(t *testing.T) *harness {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires make postgres-test")
	}
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := "auth_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.ExecContext(context.Background(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	params := u.Query()
	params.Set("search_path", schema)
	u.RawQuery = params.Encode()
	database, err := db.Open(context.Background(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Close()
		_, e := admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		if e != nil {
			t.Error(e)
		}
		_ = admin.Close()
	})
	if _, err = database.ExecContext(context.Background(), "UPDATE provider_budget_guard SET recovery_until=now()-interval '1 hour'"); err != nil {
		t.Fatal(err)
	}
	simulator, err := sim.New(sim.Config{Profile: sim.PVBattery, Seed: 17, Now: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{db: database, logs: &bytes.Buffer{}, scopes: map[string][]string{testKey("first"): {a}, testKey("second"): {a}, testKey("other"): {b}, testKey("both"): {a, b}}, sim: simulator}
	secret := bytes.Repeat([]byte{7}, 32)
	h.s, err = New(database, origin, secret, func(key string) provider.Provider {
		return testProvider{Provider: h.sim, scope: h.scopes[key], calls: &h.calls}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.s.Close)
	h.h = httpserver.New(fstest.MapFS{}, nil, slog.New(slog.NewJSONHandler(h.logs, nil)), true, h.s.Middleware)
	return h
}
func (h *harness) request(method, path, body string, c *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
	r.RemoteAddr = fmt.Sprintf("192.0.2.%d:1234", h.peer.Add(1)%250+1)
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-CSRF-Protection", "1")
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, r)
	return w
}
func (h *harness) login(key string, c *http.Cookie, confirm bool) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]any{"apiKey": key, "confirmKeyChange": confirm})
	return h.request("POST", "/v1/auth/login", string(body), c)
}
func mustCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("missing cookie status %d", w.Code)
	}
	return cookies[0]
}
func mustStatus(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d want %d: %s", w.Code, status, w.Body.String())
	}
	if code != "" {
		var e gen.Error
		if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil || string(e.Code) != code || e.RequestId == "" {
			t.Fatalf("error %s", w.Body.String())
		}
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store")
	}
}
func accountFor(t *testing.T, h *harness, c *http.Cookie) authsql.Session {
	t.Helper()
	tx, err := h.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	s, err := authsql.New(tx).LoadSession(context.Background(), sessionHash(c.Value))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func TestLoginTwoKeysKeepAccountUUIDAndUnknownKeyIsolated(t *testing.T) {
	h := setup(t)
	first := h.login(testKey("first"), nil, false)
	mustStatus(t, first, 200, "")
	c1 := mustCookie(t, first)
	s1 := accountFor(t, h, c1)
	second := h.login(testKey("second"), nil, false)
	mustStatus(t, second, 200, "")
	c2 := mustCookie(t, second)
	s2 := accountFor(t, h, c2)
	if s1.AccountID != s2.AccountID || !s1.Authorized || s2.Authorized {
		t.Fatal("identity/continuity mixed")
	}
	for _, path := range []string{"/v1/me", "/v1/preferences", "/v1/sync-consent"} {
		w := h.request("GET", path, "", c2)
		if path == "/v1/me" {
			mustStatus(t, w, 200, "")
			if strings.Contains(w.Body.String(), s1.AccountID.UUID.String()) || strings.Contains(w.Body.String(), "preferences") {
				t.Fatal("stored data leaked")
			}
		} else {
			mustStatus(t, w, 403, "continuity_required")
		}
	}
	repeated := h.login(testKey("first"), nil, false)
	mustStatus(t, repeated, 200, "")
	if !accountFor(t, h, mustCookie(t, repeated)).Authorized {
		t.Fatal("known key lost continuity")
	}
	confirmed := h.login(testKey("second"), c1, true)
	mustStatus(t, confirmed, 200, "")
	if !accountFor(t, h, mustCookie(t, confirmed)).Authorized {
		t.Fatal("confirmed key denied")
	}
	mustStatus(t, h.request("GET", "/v1/me", "", c1), 401, "session_expired")
}
func TestConcurrentFirstLoginUsesSingleAccount(t *testing.T) {
	h := setup(t)
	var wg sync.WaitGroup
	results := make(chan *httptest.ResponseRecorder, 2)
	for _, key := range []string{testKey("first"), testKey("second")} {
		wg.Go(func() { results <- h.login(key, nil, false) })
	}
	wg.Wait()
	close(results)
	var id uuid.NullUUID
	for w := range results {
		mustStatus(t, w, 200, "")
		s := accountFor(t, h, mustCookie(t, w))
		if id.Valid && id != s.AccountID {
			t.Fatal("duplicate account")
		}
		id = s.AccountID
	}
	var count int
	if err := h.db.QueryRow("SELECT count(*) FROM account").Scan(&count); err != nil || count != 1 {
		t.Fatal("accounts", count, err)
	}
}
func TestLoginAccountConflictDoesNotMerge(t *testing.T) {
	h := setup(t)
	mustStatus(t, h.login(testKey("first"), nil, false), 200, "")
	mustStatus(t, h.login(testKey("other"), nil, false), 200, "")
	w := h.login(testKey("both"), nil, false)
	mustStatus(t, w, 409, "account_conflict")
	c := mustCookie(t, w)
	s := accountFor(t, h, c)
	if s.AccountID.Valid || s.Authorized {
		t.Fatal("conflict gained account")
	}
	mustStatus(t, h.request("GET", "/v1/me", "", c), 200, "")
	list := h.request("GET", "/v1/installations", "", c)
	mustStatus(t, list, 200, "")
	var items []gen.Installation
	if err := json.Unmarshal(list.Body.Bytes(), &items); err != nil || len(items) != 2 {
		t.Fatal("isolated live unavailable", err)
	}
	mustStatus(t, h.request("GET", "/v1/installations/"+items[0].Id.String()+"/settings", "", c), 403, "continuity_required")
	var count int
	if err := h.db.QueryRow("SELECT count(*) FROM account").Scan(&count); err != nil || count != 2 {
		t.Fatal("merged accounts", count, err)
	}
}
func TestCrossTenantAndReducedScope(t *testing.T) {
	h := setup(t)
	c := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	s := accountFor(t, h, other)
	var foreign string
	if err := h.db.QueryRow("SELECT id FROM installation WHERE account_id=$1", s.AccountID).Scan(&foreign); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/settings", "/live/events", "/tariffs", "/series?period=day&date=2026-11-30&channels=pv"} {
		mustStatus(t, h.request("GET", "/v1/installations/"+foreign+path, "", c), 404, "not_found")
	}
	mustStatus(t, h.request("GET", "/v1/installations/"+uuid.NewString()+"/settings", "", c), 404, "not_found")
	own := accountFor(t, h, c)
	rows, err := authsql.New(h.db).ListScopedInstallations(context.Background(), authsql.ListScopedInstallationsParams{AccountID: own.AccountID.UUID, Scope: b})
	if err != nil || len(rows) != 0 {
		t.Fatal("repository cross-tenant read", rows, err)
	}
	if _, err = h.db.Exec("INSERT INTO installation_settings(account_id,installation_id) VALUES ($1,$2) ON CONFLICT (installation_id) DO UPDATE SET account_id=EXCLUDED.account_id", own.AccountID, foreign); err == nil {
		t.Fatal("cross-tenant settings FK accepted")
	}

}
func TestSessionFixationLogoutAndRestart(t *testing.T) {
	h := setup(t)
	key := testKey("first")
	supplied := &http.Cookie{Name: CookieName, Value: strings.Repeat("a", 64)}
	w := h.login(" \n"+key+" \t", supplied, false)
	mustStatus(t, w, 200, "")
	c := mustCookie(t, w)
	if c.Value == supplied.Value || !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode {
		t.Fatal("unsafe session cookie")
	}
	mustStatus(t, h.request("GET", "/v1/me", "", supplied), 401, "session_expired")
	s := accountFor(t, h, c)
	if bytes.Equal(s.IDHash, []byte(c.Value)) || len(s.IDHash) != 32 {
		t.Fatal("plaintext session persisted")
	}
	hook := false
	h.s.OnRevoke(func(string) { hook = true })
	mustStatus(t, h.request("POST", "/v1/auth/logout", "", c), 204, "")
	if !hook {
		t.Fatal("stream cancellation hook missing")
	}
	if _, err := h.s.credentials.Get(reference(s.IDHash, s.AccountID)); err == nil {
		t.Fatal("key survived logout")
	}
	mustStatus(t, h.request("GET", "/v1/me", "", c), 401, "session_expired")
	c = mustCookie(t, h.login(key, nil, false))
	h.s.credentials.Close()
	mustStatus(t, h.request("GET", "/v1/me", "", c), 401, "session_expired")
	if strings.Contains(h.logs.String(), key) || strings.Contains(h.logs.String(), c.Value) {
		t.Fatal("secret in captured logger")
	}
}
func TestLoginSessionExpiryAndPassiveRequests(t *testing.T) {
	h := setup(t)
	c := mustCookie(t, h.login(testKey("first"), nil, false))
	s := accountFor(t, h, c)
	mustStatus(t, h.request("GET", "/v1/me", "", c), 200, "")
	after := accountFor(t, h, c)
	if !s.ExpiresIdle.Equal(after.ExpiresIdle) {
		t.Fatal("passive request extended idle TTL")
	}
	if _, err := h.db.Exec("UPDATE session SET expires_idle=now()-interval '1 second' WHERE id_hash=$1", s.IDHash); err != nil {
		t.Fatal(err)
	}
	mustStatus(t, h.request("GET", "/v1/me", "", c), 401, "session_expired")
}
func TestCSRFLoginAndAllUnsafeRoutes(t *testing.T) {
	h := setup(t)
	for _, tc := range []struct{ origin, fetch, marker string }{{"", "", "1"}, {"null", "", "1"}, {"https://sibling.example.test", "same-site", "1"}, {origin, "cross-site", "1"}, {origin, "same-origin", ""}} {
		r := httptest.NewRequest("POST", origin+"/v1/auth/login", strings.NewReader(`{}`))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Sec-Fetch-Site", tc.fetch)
		r.Header.Set("X-CSRF-Protection", tc.marker)
		w := httptest.NewRecorder()
		h.h.ServeHTTP(w, r)
		mustStatus(t, w, 403, "csrf_rejected")
	}
	if h.calls.Load() != 0 {
		t.Fatal("CSRF called upstream")
	}
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		mustStatus(t, h.request(method, "/v1/auth/logout", "", nil), 401, "session_expired")
	}
}
func TestMalformedLoginAndLimitsNeverCallProvider(t *testing.T) {
	h := setup(t)
	for _, body := range []string{`{}`, `{"apiKey":"bad"}`, `{"apiKey":"` + strings.Repeat("x", 5000) + `"}`, `{"apiKey":"bad","unknown":true}`, `{} {}`} {
		mustStatus(t, h.request("POST", "/v1/auth/login", body, nil), 400, "")
	}
	if h.calls.Load() != 0 {
		t.Fatal("malformed login called provider")
	}
	r := httptest.NewRequest("POST", origin+"/v1/auth/login", strings.NewReader(`{}`))
	r.RemoteAddr = "192.0.2.254:123"
	r.Header.Set("Origin", origin)
	r.Header.Set("X-CSRF-Protection", "1")
	for i := range 6 {
		w := httptest.NewRecorder()
		h.h.ServeHTTP(w, r.Clone(context.Background()))
		if i == 5 {
			mustStatus(t, w, 429, "login_rate_limited")
		}
	}
}
func TestLoginRejectsInsecureTransportAndUntrustedForwardedIP(t *testing.T) {
	h := setup(t)
	r := httptest.NewRequest("POST", "http://energy.example.test/v1/auth/login", strings.NewReader(`{}`))
	r.Header.Set("Origin", origin)
	r.Header.Set("X-CSRF-Protection", "1")
	r.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, r)
	mustStatus(t, w, 403, "csrf_rejected")
	r.RemoteAddr = "192.0.2.1:123"
	r.Header.Set("X-Forwarded-For", "203.0.113.1")
	if h.s.clientPeer(r) != r.RemoteAddr {
		t.Fatal("trusted spoofed IP")
	}
	h.s.trustedProxies = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	if h.s.clientPeer(r) != "203.0.113.1:0" {
		t.Fatal("trusted proxy did not resolve client")
	}
}

func TestLoginActivityRotationAndAbsoluteExpiry(t *testing.T) {
	h := setup(t)
	c := mustCookie(t, h.login(testKey("first"), nil, false))
	session := accountFor(t, h, c)
	if _, err := h.db.Exec("UPDATE session SET rotated_at=now()-interval '25 hours',created_at=now()-interval '2 days',expires_idle=now()+interval '1 hour' WHERE id_hash=$1", session.IDHash); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", origin+"/v1/me", nil)
	r.AddCookie(c)
	r.Header.Set("Origin", origin)
	r.Header.Set("X-User-Activity", "1")
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, r)
	mustStatus(t, w, 200, "")
	rotated := mustCookie(t, w)
	if rotated.Value == c.Value {
		t.Fatal("session was not rotated")
	}
	mustStatus(t, h.request("GET", "/v1/me", "", c), 401, "session_expired")
	s := accountFor(t, h, rotated)
	if !s.ExpiresAbs.Equal(session.ExpiresAbs) || s.ExpiresIdle.Before(time.Now().Add(11*time.Hour)) {
		t.Fatal("rotation changed absolute limit or did not extend idle")
	}
	if _, err := h.s.credentials.Get(reference(session.IDHash, session.AccountID)); err == nil {
		t.Fatal("old credential survived rotation")
	}
	if _, err := h.db.Exec("UPDATE session SET expires_idle=now()-interval '1 hour',expires_abs=now()-interval '1 second' WHERE id_hash=$1", s.IDHash); err != nil {
		t.Fatal(err)
	}
	mustStatus(t, h.request("GET", "/v1/me", "", rotated), 401, "session_expired")
}
func TestLoginReducedScopeRevalidatesAndStaleScopeFailsClosed(t *testing.T) {
	h := setup(t)
	w := h.login(testKey("both"), nil, false)
	mustStatus(t, w, 200, "")
	c := mustCookie(t, w)
	session := accountFor(t, h, c)
	var removed uuid.UUID
	if err := h.db.QueryRow("SELECT id FROM installation WHERE external_uuid=$1", b).Scan(&removed); err != nil {
		t.Fatal(err)
	}
	h.scopes[testKey("both")] = []string{a}
	if _, err := h.db.Exec("UPDATE session SET scope_checked_at=now()-interval '16 minutes' WHERE id_hash=$1", session.IDHash); err != nil {
		t.Fatal(err)
	}
	mustStatus(t, h.request("GET", "/v1/installations/"+removed.String()+"/settings", "", c), 404, "not_found")
	updated := accountFor(t, h, c)
	scope, err := parseScope(updated.ScopeInstallations)
	if err != nil || len(scope) != 1 || scope[0].String() != a {
		t.Fatal("scope not reduced", scope, err)
	}
	if _, err = h.db.Exec("UPDATE session SET scope_checked_at=now()-interval '16 minutes' WHERE id_hash=$1", session.IDHash); err != nil {
		t.Fatal(err)
	}
	if _, err = h.db.Exec("UPDATE provider_budget_guard SET recovery_until=now()+interval '1 hour'"); err != nil {
		t.Fatal(err)
	}
	mustStatus(t, h.request("GET", "/v1/me", "", c), 429, "provider_rate_limited")
	calls := h.calls.Load()
	mustStatus(t, h.request("GET", "/v1/me", "", c), 429, "provider_rate_limited")
	if h.calls.Load() != calls {
		t.Fatal("provider called during recovery pause")
	}
	if _, err = h.db.Exec("UPDATE provider_budget_guard SET recovery_until=now()-interval '1 hour'"); err != nil {
		t.Fatal(err)
	}
	mustStatus(t, h.request("GET", "/v1/me", "", c), 200, "")
}
func TestLoginProviderFailuresAndNoInstallation(t *testing.T) {
	h := setup(t)
	for _, tc := range []struct {
		class  provider.ErrorClass
		status int
		code   string
	}{{provider.KeyInvalid, 401, "key_invalid"}, {provider.Forbidden, 403, "key_forbidden"}, {provider.Unavailable, 503, "provider_unavailable"}, {provider.RateLimited, 429, "provider_rate_limited"}} {
		simulator, err := sim.New(sim.Config{Profile: sim.PVBattery, Seed: 17, Now: time.Now().UTC(), Failure: tc.class})
		if err != nil {
			t.Fatal(err)
		}
		h.sim = simulator
		w := h.login(testKey(string(tc.class)), nil, false)
		mustStatus(t, w, tc.status, tc.code)
	}
	simulator, err := sim.New(sim.Config{Profile: sim.PVBattery, Seed: 17, Now: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	h.sim = simulator
	mustStatus(t, h.login(testKey("empty"), nil, false), 403, "no_installation")
}
func TestLoginIsolatedLiveCannotApproveContinuity(t *testing.T) {
	h := setup(t)
	first := mustCookie(t, h.login(testKey("first"), nil, false))
	unknown := mustCookie(t, h.login(testKey("second"), nil, false))
	mustStatus(t, h.login(testKey("second"), unknown, true), 403, "continuity_required")
	mustStatus(t, h.login(testKey("other"), first, true), 409, "account_mismatch")
}
func TestLoginAdvisoryLocksSerializeIndependentResolvers(t *testing.T) {
	h := setup(t)
	var wg sync.WaitGroup
	results := make(chan uuid.NullUUID, 2)
	errs := make(chan error, 2)
	for i := range 2 {
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			tx, err := h.db.BeginTx(ctx, nil)
			if err != nil {
				errs <- err
				return
			}
			defer func() { _ = tx.Rollback() }()
			id, _, _, err := h.s.resolve(ctx, tx, []uuid.UUID{uuid.MustParse(a)}, h.s.verifier(fmt.Sprint(i)), uuid.NullUUID{})
			if err != nil {
				errs <- err
				return
			}
			if err = tx.Commit(); err != nil {
				errs <- err
				return
			}
			results <- id
		})
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	var first uuid.NullUUID
	for id := range results {
		if first.Valid && first != id {
			t.Fatal("advisory locks allowed duplicate account")
		}
		first = id
	}
}
func TestLoginIPAndGlobalLimits(t *testing.T) {
	l, err := newLimits()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := range 6 {
		allowed := l.allow("192.0.2.1:42", now)
		if allowed != (i < 5) {
			t.Fatal("IP limit", i)
		}
	}
	for i := range 25 {
		allowed := l.allow(fmt.Sprintf("198.51.100.%d:42", i+1), now)
		if allowed != (i < 24) {
			t.Fatal("global limit", i)
		}
	}
	if !l.allow("192.0.2.1:42", now.Add(10*time.Minute)) {
		t.Fatal("bucket did not expire")
	}
	if len(l.ips) != 1 {
		t.Fatal("expired IP buckets retained")
	}
}

// controlledProvider permits deterministic failure and in-flight lifecycle tests.
type controlledProvider struct {
	provider.Provider
	list func(context.Context, provider.Conditional) (provider.Installations, error)
}

func (p controlledProvider) ListInstallations(ctx context.Context, c provider.Conditional) (provider.Installations, error) {
	return p.list(ctx, c)
}
func staleScope(t *testing.T, h *harness, c *http.Cookie) {
	t.Helper()
	if _, err := h.db.Exec("UPDATE session SET scope_checked_at=now()-interval '16 minutes' WHERE id_hash=$1", sessionHash(c.Value)); err != nil {
		t.Fatal(err)
	}
}
func awaitResponse(t *testing.T, done <-chan *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	t.Helper()
	select {
	case w := <-done:
		return w
	case <-time.After(5 * time.Second):
		t.Fatal("request blocked by unrelated I/O")
		return nil
	}
}
func TestRefreshFailuresPreserveOrRevokeCredential(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		items  []provider.Installation
		status int
		code   string
		revoke bool
	}{
		{"unavailable", &provider.Error{Class: provider.Unavailable}, nil, 503, "provider_unavailable", false},
		{"timeout", context.DeadlineExceeded, nil, 503, "provider_unavailable", false},
		{"rate", &provider.Error{Class: provider.RateLimited}, nil, 429, "provider_rate_limited", false},
		{"invalid-key", &provider.Error{Class: provider.KeyInvalid}, nil, 401, "key_invalid", true},
		{"unauthorized", &provider.Error{Class: provider.Unauthorized}, nil, 401, "key_invalid", true},
		{"forbidden", &provider.Error{Class: provider.Forbidden}, nil, 403, "key_forbidden", true},
		{"empty", nil, nil, 403, "scope_revoked", true},
		{"invalid-scope", nil, []provider.Installation{{ID: "invalid"}}, 403, "scope_revoked", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := setup(t)
			c := mustCookie(t, h.login(testKey("first"), nil, false))
			staleScope(t, h, c)
			factory := h.s.factory
			h.s.factory = func(key string) provider.Provider {
				return controlledProvider{Provider: factory(key), list: func(context.Context, provider.Conditional) (provider.Installations, error) {
					return provider.Installations{Items: tc.items}, tc.err
				}}
			}
			mustStatus(t, h.request("GET", "/v1/me", "", c), tc.status, tc.code)
			h.s.factory = factory
			if tc.revoke {
				mustStatus(t, h.request("GET", "/v1/me", "", c), 401, "session_expired")
			} else {
				// Simulate the end of the provider's recovery pause.
				if _, err := h.db.Exec("UPDATE provider_budget_state SET blocked_until=now()-interval '1 hour',probe_until=now()-interval '1 hour'"); err != nil {
					t.Fatal(err)
				}
				mustStatus(t, h.request("GET", "/v1/me", "", c), 200, "")
			}
		})
	}
}

func TestSlowProviderDoesNotBlockOtherSessionsAndLogoutFencesResult(t *testing.T) {
	for _, keyChange := range []bool{false, true} {
		t.Run(fmt.Sprint("key-change-", keyChange), func(t *testing.T) {
			h := setup(t)
			c := mustCookie(t, h.login(testKey("first"), nil, false))
			other := mustCookie(t, h.login(testKey("other"), nil, false))
			if !keyChange {
				staleScope(t, h, c)
			}
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			defer unblock()
			factory := h.s.factory
			h.s.factory = func(key string) provider.Provider {
				p := factory(key)
				if key != testKey("first") {
					return p
				}
				return controlledProvider{Provider: p, list: func(ctx context.Context, cond provider.Conditional) (provider.Installations, error) {
					close(entered)
					select {
					case <-release:
					case <-ctx.Done():
						return provider.Installations{}, ctx.Err()
					}
					return p.ListInstallations(ctx, cond)
				}}
			}
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() {
				if keyChange {
					done <- h.login(testKey("second"), c, true)
				} else {
					done <- h.request("GET", "/v1/me", "", c)
				}
			}()
			select {
			case <-entered:
			case <-time.After(5 * time.Second):
				t.Fatal("provider not reached")
			}
			otherDone := make(chan *httptest.ResponseRecorder, 1)
			go func() { otherDone <- h.request("GET", "/v1/me", "", other) }()
			mustStatus(t, awaitResponse(t, otherDone), 200, "")
			go func() { otherDone <- h.request("POST", "/v1/auth/logout", "", c) }()
			mustStatus(t, awaitResponse(t, otherDone), 204, "")
			unblock()
			if keyChange {
				mustStatus(t, awaitResponse(t, done), 403, "continuity_required")
				var known bool
				if err := h.db.QueryRow("SELECT EXISTS (SELECT 1 FROM credential_verifier WHERE verifier=$1)", h.s.verifier(testKey("second"))).Scan(&known); err != nil {
					t.Fatal(err)
				}
				if known {
					t.Fatal("logged-out session approved replacement key")
				}
			} else {
				mustStatus(t, awaitResponse(t, done), 401, "session_expired")
			}
			mustStatus(t, h.request("GET", "/v1/me", "", c), 401, "session_expired")
		})
	}
}

func TestSlowHandlerDoesNotBlockSessionsAndLogoutFencesOutput(t *testing.T) {
	h := setup(t)
	c := mustCookie(t, h.login(testKey("first"), nil, false))
	other := mustCookie(t, h.login(testKey("other"), nil, false))
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	handler := h.s.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
		w.Header().Set("X-Private", "secret")
		_, _ = w.Write([]byte("private-result"))
	}))
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		r := httptest.NewRequest("GET", origin+"/v1/export", nil)
		r.AddCookie(c)
		w := httptest.NewRecorder()
		w.Header().Set("X-Request-ID", "test-fenced-handler")
		handler.ServeHTTP(w, r)
		done <- w
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("handler not reached")
	}
	otherDone := make(chan *httptest.ResponseRecorder, 1)
	go func() { otherDone <- h.request("GET", "/v1/me", "", other) }()
	mustStatus(t, awaitResponse(t, otherDone), 200, "")
	go func() { otherDone <- h.request("POST", "/v1/auth/logout", "", c) }()
	mustStatus(t, awaitResponse(t, otherDone), 204, "")
	unblock()
	w := awaitResponse(t, done)
	mustStatus(t, w, 401, "session_expired")
	if strings.Contains(w.Body.String(), "private-result") || w.Header().Get("X-Private") != "" {
		t.Fatal("revoked response leaked")
	}
}

func TestLogoutWithoutProcessCredentialDeletesSession(t *testing.T) {
	for _, expired := range []bool{false, true} {
		t.Run(fmt.Sprint("expired-", expired), func(t *testing.T) {
			h := setup(t)
			c := mustCookie(t, h.login(testKey("first"), nil, false))
			session := accountFor(t, h, c)
			if expired {
				if _, err := h.db.Exec("UPDATE session SET expires_idle=now()-interval '1 second' WHERE id_hash=$1", session.IDHash); err != nil {
					t.Fatal(err)
				}
			}
			h.s.credentials.Close()
			calls := h.calls.Load()
			w := h.request("POST", "/v1/auth/logout", "", c)
			mustStatus(t, w, 204, "")
			cleared := mustCookie(t, w)
			if cleared.Value != "" || cleared.MaxAge != -1 || !cleared.Expires.Before(time.Now()) {
				t.Fatal("logout did not expire cookie")
			}
			var exists bool
			if err := h.db.QueryRow("SELECT EXISTS (SELECT 1 FROM session WHERE id_hash=$1)", session.IDHash).Scan(&exists); err != nil {
				t.Fatal(err)
			}
			if exists {
				t.Fatal("session survived logout without process credential")
			}
			if h.calls.Load() != calls {
				t.Fatal("logout called provider")
			}
		})
	}
}

func TestLoginDeadlinePreservesPreviousSession(t *testing.T) {
	for _, confirm := range []bool{false, true} {
		t.Run(fmt.Sprint("confirm-", confirm), func(t *testing.T) {
			h := setup(t)
			c := mustCookie(t, h.login(testKey("first"), nil, false))
			factory := h.s.factory
			blockedKey := testKey("second")
			if confirm {
				blockedKey = testKey("first")
			}
			h.s.factory = func(key string) provider.Provider {
				p := factory(key)
				if key != blockedKey {
					return p
				}
				return controlledProvider{Provider: p, list: func(ctx context.Context, _ provider.Conditional) (provider.Installations, error) {
					<-ctx.Done()
					return provider.Installations{}, ctx.Err()
				}}
			}
			body, err := json.Marshal(map[string]any{"apiKey": testKey("second"), "confirmKeyChange": confirm})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			r := httptest.NewRequest("POST", origin+"/v1/auth/login", bytes.NewReader(body)).WithContext(ctx)
			r.AddCookie(c)
			r.Header.Set("Origin", origin)
			r.Header.Set("X-CSRF-Protection", "1")
			w := httptest.NewRecorder()
			h.h.ServeHTTP(w, r)
			mustStatus(t, w, 503, "provider_unavailable")
			if len(w.Result().Cookies()) != 0 {
				t.Fatal("timeout replaced previous cookie")
			}
			h.s.factory = factory
			mustStatus(t, h.request("GET", "/v1/me", "", c), 200, "")
		})
	}
}

func TestLoginRecoveryIsServiceStarting(t *testing.T) {
	h := setup(t)
	if _, err := h.db.Exec("UPDATE provider_budget_guard SET recovery_until=now()+interval '10 minutes'"); err != nil {
		t.Fatal(err)
	}
	w := h.request("POST", "/v1/auth/login", `{"apiKey":"`+testKey("first")+`"}`, nil)
	mustStatus(t, w, 429, "service_starting")
	if w.Header().Get("Retry-After") == "" || h.calls.Load() != 0 {
		t.Fatal("recovery must provide retry and never call EKD")
	}
}
