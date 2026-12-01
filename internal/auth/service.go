// Package auth implements scoped, continuity-protected passwordless sessions.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/LeonNonnast/ekd_board/internal/kpi"
	seed "github.com/LeonNonnast/ekd_board/kpi"
	"math"
	"net/http"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/budget"
	"github.com/LeonNonnast/ekd_board/internal/credentials/memory"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/cached"
	"github.com/google/uuid"
)

const CookieName = "__Host-energy_session"
const idle = 12 * time.Hour
const absolute = 7 * 24 * time.Hour

var keyFormat = regexp.MustCompile(`^v1_[0-9]+_[A-Za-z0-9_-]+$`)

type Factory func(string) provider.Provider

// Service has one process-local credential store; deploy exactly one replica.
// mu serializes credential/session updates and finite response emission.
// Provider I/O and downstream handlers run outside mu; their results are fenced.
type Service struct {
	exports        map[uuid.UUID]accountExport
	stored         *stored.Cipher
	kpis           *kpi.Catalog
	db             *sql.DB
	credentials    *memory.Store
	budget         *budget.Store
	pre            *budget.Prelogin
	limits         *limits
	factory        Factory
	origin         string
	trustedProxies []netip.Prefix
	verifierKey    []byte
	mu             sync.Mutex
	scopeFlights   map[string]*scopeFlight
	hooks          []func(string)
	liveCache      *cached.Cache
}

func New(db *sql.DB, origin string, verifierKey []byte, factory Factory, trustedProxies ...netip.Prefix) (*Service, error) {
	if db == nil || len(verifierKey) != 32 || factory == nil || !strings.HasPrefix(origin, "https://") {
		return nil, errors.New("auth configuration invalid")
	}
	sources, err := seed.Sources()
	if err != nil {
		return nil, err
	}
	catalog, err := kpi.Compile(context.Background(), sources)
	if err != nil {
		return nil, fmt.Errorf("starting KPI catalog: %w", err)
	}
	mem, err := memory.New()
	if err != nil {
		return nil, err
	}
	pre, err := budget.NewPrelogin()
	if err != nil {
		mem.Close()
		return nil, err
	}
	l, err := newLimits()
	if err != nil {
		mem.Close()
		return nil, err
	}
	return &Service{exports: make(map[uuid.UUID]accountExport), kpis: catalog, liveCache: cached.New(budget.New(db), 256, 16<<20), db: db, credentials: mem, budget: budget.New(db), pre: pre, limits: l, factory: factory, trustedProxies: append([]netip.Prefix(nil), trustedProxies...), origin: strings.TrimSuffix(origin, "/"), verifierKey: append([]byte(nil), verifierKey...)}, nil
}
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.credentials.Close()
	for id, item := range s.exports {
		clear(item.archive)
		delete(s.exports, id)
	}
	clear(s.verifierKey)
}

// OnRevoke registers P4 cancellation hooks before the HTTP server starts.
// Hooks must return promptly and must not call back into Service.
func (s *Service) OnRevoke(hook func(string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hooks = append(s.hooks, hook)
}
func (s *Service) revoke(hash []byte, account uuid.NullUUID) {
	s.credentials.Delete(reference(hash, account))
	s.liveCache.RevokeContext(hex.EncodeToString(hash))
	for _, h := range s.hooks {
		h(hex.EncodeToString(hash))
	}
}
func reference(hash []byte, account uuid.NullUUID) string {
	return hex.EncodeToString(hash) + ":" + account.UUID.String()
}
func sessionHash(raw string) []byte { h := sha256.Sum256([]byte(raw)); return h[:] }
func freshID() (string, []byte, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", nil, err
	}
	raw := hex.EncodeToString(b[:])
	return raw, sessionHash(raw), nil
}
func (s *Service) verifier(key string) []byte {
	h := hmac.New(sha256.New, s.verifierKey)
	_, _ = h.Write([]byte("credential-verifier:v1:" + key))
	return h.Sum(nil)
}
func normalizeKey(key string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, key)
}
func parseScope(raw json.RawMessage) ([]uuid.UUID, error) {
	var scope []uuid.UUID
	err := json.Unmarshal(raw, &scope)
	if err != nil || len(scope) == 0 {
		return nil, errors.New("invalid scope")
	}
	return scope, nil
}
func scopeText(scope []uuid.UUID) string {
	parts := make([]string, len(scope))
	for i, id := range scope {
		parts[i] = id.String()
	}
	return strings.Join(parts, ",")
}
func installationScope(items []provider.Installation) ([]uuid.UUID, error) {
	seen := map[uuid.UUID]bool{}
	for _, it := range items {
		id, err := uuid.Parse(it.ID)
		if err != nil || id == uuid.Nil {
			return nil, errors.New("invalid scope")
		}
		seen[id] = true
	}
	scope := make([]uuid.UUID, 0, len(seen))
	for id := range seen {
		scope = append(scope, id)
	}
	sort.Slice(scope, func(i, j int) bool { return scope[i].String() < scope[j].String() })
	return scope, nil
}

// resolve must run only after successful current provider authentication.
func (s *Service) resolve(ctx context.Context, tx *sql.Tx, scope []uuid.UUID, verifier []byte, confirmed uuid.NullUUID) (uuid.NullUUID, bool, []uuid.UUID, error) {
	q := authsql.New(tx)
	for _, id := range scope {
		if err := q.LockInstallation(ctx, "ekd:"+id.String()); err != nil {
			return uuid.NullUUID{}, false, nil, err
		}
	}
	accounts, err := q.FindAccounts(ctx, scopeText(scope))
	if err != nil {
		return uuid.NullUUID{}, false, nil, err
	}
	if len(accounts) > 1 {
		for _, id := range accounts {
			if err = q.Audit(ctx, authsql.AuditParams{AccountID: id, EventType: "account_conflict"}); err != nil {
				return uuid.NullUUID{}, false, nil, err
			}
		}
		return uuid.NullUUID{}, false, accounts, nil
	}
	created := len(accounts) == 0
	var id uuid.UUID
	if created {
		id = uuid.New()
		if err = q.CreateAccount(ctx, id); err != nil {
			return uuid.NullUUID{}, false, nil, err
		}
		accounts = []uuid.UUID{id}
	} else {
		id = accounts[0]
	}
	for _, external := range scope {
		if err = q.BindInstallation(ctx, authsql.BindInstallationParams{ExternalUuid: external, AccountID: id}); err != nil {
			return uuid.NullUUID{}, false, nil, err
		}
		if err = q.CreateInstallation(ctx, authsql.CreateInstallationParams{ID: uuid.New(), AccountID: id, ExternalUuid: external}); err != nil {
			return uuid.NullUUID{}, false, nil, err
		}
	}
	authorized, err := q.VerifierKnown(ctx, authsql.VerifierKnownParams{AccountID: id, Version: 1, Verifier: verifier})
	if err != nil {
		return uuid.NullUUID{}, false, nil, err
	}
	if created || (confirmed.Valid && confirmed.UUID == id) {
		authorized = true
		if err = q.BindVerifier(ctx, authsql.BindVerifierParams{AccountID: id, Version: 1, Verifier: verifier}); err != nil {
			return uuid.NullUUID{}, false, nil, err
		}
	}
	if err = q.CreatePreferences(ctx, id); err != nil {
		return uuid.NullUUID{}, false, nil, err
	}
	if err = q.CreateSettings(ctx, authsql.CreateSettingsParams{AccountID: id, Scope: scopeText(scope)}); err != nil {
		return uuid.NullUUID{}, false, nil, err
	}
	eventType := "login"
	if confirmed.Valid && confirmed.UUID == id {
		eventType = "key_change"
	}
	if err = q.Audit(ctx, authsql.AuditParams{AccountID: id, EventType: eventType}); err != nil {
		return uuid.NullUUID{}, false, nil, err
	}
	return uuid.NullUUID{UUID: id, Valid: true}, authorized, accounts, nil
}

func (s *Service) providerCall(ctx context.Context, key string, accounts []uuid.UUID, fn func() error) error {
	return s.providerCallWithPriority(ctx, key, accounts, budget.Login, fn)
}
func (s *Service) providerCallWithPriority(ctx context.Context, key string, accounts []uuid.UUID, priority budget.Priority, fn func() error) error {
	reservations := make([]budget.Reservation, len(accounts))
	if len(accounts) == 0 {
		r, err := s.pre.Reserve(ctx, key)
		if err != nil {
			return err
		}
		if !r.OK {
			return &throttled{"provider_rate_limited", r.WaitUntil}
		}
	} else {
		for i, id := range accounts {
			r, err := s.budget.Reserve(ctx, id.String(), priority)
			if err != nil {
				return err
			}
			if !r.OK {
				return &throttled{"provider_rate_limited", r.WaitUntil}
			}
			reservations[i] = r
		}
	}
	err := fn()
	var pe *provider.Error
	if len(accounts) == 0 && errors.As(err, &pe) && pe.Class == provider.RateLimited {
		if until, e := s.pre.Block429(key, pe.RetryAt); e != nil {
			return e
		} else {
			return &throttled{"provider_rate_limited", until}
		}
	}

	for i, id := range accounts {
		var pe *provider.Error
		if errors.As(err, &pe) && pe.Class == provider.RateLimited {
			if until, e := s.budget.Block429(ctx, id.String(), pe.RetryAt); e != nil {
				return e
			} else {
				pe.RetryAt = until
			}
		} else if err == nil {
			if e := s.budget.Complete(ctx, id.String(), reservations[i]); e != nil {
				return e
			}
		}
	}
	return err
}
func (s *Service) validate(ctx context.Context, key string, accounts []uuid.UUID, attempts ...map[time.Time]int64) ([]uuid.UUID, sql.NullTime, error) {
	p := s.factory(key)
	record := func() {
		if len(attempts) > 0 {
			attempts[0][time.Now().UTC().Truncate(15*time.Minute)]++
		}
	}
	var list provider.Installations
	err := s.providerCall(ctx, key, accounts, func() error {
		var e error
		record()
		list, e = p.ListInstallations(ctx, provider.Conditional{})
		return e
	})
	if err != nil {
		return nil, sql.NullTime{}, err
	}
	if list.NotModified {
		return nil, sql.NullTime{}, errors.New("scope unavailable")
	}
	scope, err := installationScope(list.Items)
	if err != nil {
		return nil, sql.NullTime{}, err
	}
	if len(scope) == 0 {
		return nil, sql.NullTime{}, &failure{403, "no_installation"}
	}
	var info provider.KeyInformation
	err = s.providerCall(ctx, key, accounts, func() error { var e error; record(); info, e = p.KeyInfo(ctx, provider.Conditional{}); return e })
	if err != nil {
		return nil, sql.NullTime{}, err
	}
	expiry := sql.NullTime{}
	if info.NotModified {
		return nil, expiry, errors.New("expiry unavailable")
	}
	if info.ValidUntil != nil {
		expiry = sql.NullTime{Time: info.ValidUntil.UTC(), Valid: true}
		if !time.Now().Before(expiry.Time) {
			return nil, expiry, &failure{401, "key_expired"}
		}
	}
	return scope, expiry, nil
}

type failure struct {
	status int
	code   string
}

func (e *failure) Error() string { return e.code }

type throttled struct {
	code  string
	until time.Time
}

func (e *throttled) Error() string                        { return e.code }
func fail(w http.ResponseWriter, status int, code string) { writeFailure(w, status, code, time.Time{}) }
func writeFailure(w http.ResponseWriter, status int, code string, until time.Time) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	body := gen.Error{Code: gen.ErrorCode(code), RequestId: w.Header().Get("X-Request-ID")}
	if status == 429 {
		seconds := max(1, int(math.Ceil(time.Until(until).Seconds())))
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		body.RetryAfterSeconds = &seconds
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func respondError(w http.ResponseWriter, err error) {
	var rate *throttled
	if errors.As(err, &rate) {
		writeFailure(w, 429, rate.code, rate.until)
		return
	}
	var f *failure
	if errors.As(err, &f) {
		fail(w, f.status, f.code)
		return
	}
	var pe *provider.Error
	if errors.As(err, &pe) {
		switch pe.Class {
		case provider.KeyInvalid, provider.Unauthorized:
			fail(w, 401, "key_invalid")
			return
		case provider.Forbidden:
			fail(w, 403, "key_forbidden")
			return
		case provider.RateLimited:
			writeFailure(w, 429, "provider_rate_limited", pe.RetryAt)
			return
		}
	}
	fail(w, 503, "provider_unavailable")
}
func cookie(w http.ResponseWriter, raw string, expires time.Time) {
	age := int(time.Until(expires).Seconds())
	if raw == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: raw, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: age, Expires: expires})
}
func earliest(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
