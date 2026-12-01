package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/api/gen"
	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/google/uuid"
)

// RequestTimeout leaves time to send an error before the server write deadline.
const RequestTimeout = 25 * time.Second

type accessKey struct{}

// Access contains server-verified metadata only. Never accept this from a client.
type Access struct {
	SessionHash   string
	AccountID     uuid.NullUUID
	Authorized    bool
	Installations map[uuid.UUID]uuid.UUID
	ExpiresAt     time.Time
}

func FromContext(ctx context.Context) (Access, bool) {
	a, ok := ctx.Value(accessKey{}).(Access)
	return a, ok
}
func (s *Service) sameOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == s.origin && (r.Header.Get("Sec-Fetch-Site") == "" || r.Header.Get("Sec-Fetch-Site") == "same-origin")
}
func (s *Service) transport(r *http.Request) bool {
	u, err := url.Parse(s.origin)
	return err == nil && r.Host == u.Host && (r.TLS != nil || (s.trustedPeer(r.RemoteAddr) && r.Header.Get("X-Forwarded-Proto") == "https"))
}

// Middleware guards all private routes, including handlers added in later tasks.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if !s.transport(r) {
			fail(w, 403, "csrf_rejected")
			return
		}
		unsafe := r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS"
		if unsafe && (!s.sameOrigin(r) || r.Header.Get("X-CSRF-Protection") != "1") {
			fail(w, 403, "csrf_rejected")
			return
		}
		if strings.HasSuffix(r.URL.Path, "/live/events") && r.Header.Get("Origin") != "" && !s.sameOrigin(r) {
			fail(w, 403, "csrf_rejected")
			return
		}
		streamContext := r.Context()
		ctx, cancel := context.WithTimeout(r.Context(), RequestTimeout)
		defer cancel()
		r = r.WithContext(ctx)
		if r.URL.Path == "/v1/auth/login" && r.Method == "POST" {
			s.login(w, r)
			return
		}
		var dispatched authsql.Session
		forward := func() bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			session, key, err := s.load(ctx, r)
			defer clear(key)
			if r.URL.Path == "/v1/auth/logout" && r.Method == "POST" {
				// Expire the cookie even when the process credential or DB is unavailable.
				cookie(w, "", time.Unix(1, 0))
				if len(session.IDHash) != 0 {
					// A DB session remains revocable after credential loss or expiry.
					s.revoke(session.IDHash, session.AccountID)
					if err = s.logout(ctx, session); err != nil {
						respondError(w, err)
						return false
					}
					w.WriteHeader(204)
				} else {
					respondError(w, err)
				}
				return false
			}
			if err != nil {
				respondError(w, err)
				return false
			}
			if err = s.refresh(ctx, r, &session, key); err != nil {
				respondError(w, err)
				return false
			}
			// Only explicit same-origin activity extends idle expiry; polling/reconnects do not.
			if r.Header.Get("X-User-Activity") == "1" && s.sameOrigin(r) {
				if err = s.activity(ctx, w, &session, key); err != nil {
					respondError(w, err)
					return false
				}
			}
			installations, err := s.installations(ctx, session)
			if err != nil {
				respondError(w, err)
				return false
			}
			access := Access{SessionHash: hex.EncodeToString(session.IDHash), AccountID: session.AccountID, Authorized: session.Authorized, Installations: installations, ExpiresAt: session.ExpiresIdle}
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) >= 3 && parts[1] == "installations" {
				id, e := uuid.Parse(parts[2])
				if e != nil {
					fail(w, 404, "not_found")
					return false
				}
				if _, ok := installations[id]; !ok {
					fail(w, 404, "not_found")
					return false
				}
				if len(parts) > 3 && (parts[3] == "settings" || parts[3] == "tariffs") && !session.Authorized {
					fail(w, 403, "continuity_required")
					return false
				}
			}
			if !session.Authorized && (r.URL.Path == "/v1/preferences" || r.URL.Path == "/v1/account" || r.URL.Path == "/v1/export" || strings.HasPrefix(r.URL.Path, "/v1/export/") || strings.HasPrefix(r.URL.Path, "/v1/sync-")) {
				fail(w, 403, "continuity_required")
				return false
			}
			switch {
			case r.URL.Path == "/v1/me" && r.Method == "GET":
				s.writeMe(w, session)
			case r.URL.Path == "/v1/installations" && r.Method == "GET":
				names := map[uuid.UUID]string{}
				if session.Authorized && session.AccountID.Valid {
					scope, e := parseScope(session.ScopeInstallations)
					if e != nil {
						respondError(w, e)
						return false
					}
					rows, e := authsql.New(s.db).ScopedNames(ctx, authsql.ScopedNamesParams{AccountID: session.AccountID.UUID, Scope: scopeText(scope)})
					if e != nil {
						respondError(w, e)
						return false
					}
					for _, row := range rows {
						names[row.ID] = row.Name
					}
				}
				items := make([]gen.Installation, 0, len(installations))
				for id := range installations {
					items = append(items, gen.Installation{Id: id, Name: names[id], Timezone: "Europe/Berlin", Channels: []gen.Channel{}})
				}
				slices.SortFunc(items, func(a, b gen.Installation) int { return strings.Compare(a.Id.String(), b.Id.String()) })
				writeJSON(w, items)
			default:
				dispatched = session
				r = r.WithContext(context.WithValue(ctx, accessKey{}, access))
				return true
			}
			return false
		}()
		if !forward {
			return
		}
		if r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/live/events") {
			// Authorization above is finite; the stream checks every event itself.
			access, _ := FromContext(r.Context())
			next.ServeHTTP(w, r.WithContext(context.WithValue(streamContext, accessKey{}, access)))
			return
		}
		// Deletion emits its own response while holding the auth lock: its successful
		// commit intentionally destroys the session used by the normal output fence.
		if r.Method == "DELETE" && r.URL.Path == "/v1/account" {
			s.accountRights(w, r)
			return
		}
		// Handlers may perform slow I/O. Fence their buffered output after logout,
		// rotation, expiry or a concurrent scope change without holding mu during I/O.
		response := &privateResponse{header: w.Header().Clone()}
		if !s.productRoutes(response, r) {
			next.ServeHTTP(response, r)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		current, key, err := s.loadHash(ctx, dispatched.IDHash)
		clear(key)
		if err != nil {
			respondError(w, err)
			return
		}
		if !bytes.Equal(current.ScopeInstallations, dispatched.ScopeInstallations) || !time.Now().Before(current.ScopeCheckedAt.Add(15*time.Minute)) {
			fail(w, 503, "provider_unavailable")
			return
		}
		for name, values := range response.header {
			w.Header()[name] = values
		}
		w.WriteHeader(response.statusCode())
		_, _ = w.Write(response.body.Bytes())
	})
}

// privateResponse is for finite private responses; SSE needs event-level fencing
// when its currently unimplemented handler is connected (ADR-018).
type privateResponse struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (w *privateResponse) Header() http.Header { return w.header }
func (w *privateResponse) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}
func (w *privateResponse) Write(b []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	return w.body.Write(b)
}
func (w *privateResponse) statusCode() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func (s *Service) load(ctx context.Context, r *http.Request) (authsql.Session, []byte, error) {
	expired := &failure{401, "session_expired"}
	c, err := r.Cookie(CookieName)
	if err != nil || len(c.Value) != 64 {
		return authsql.Session{}, nil, expired
	}
	if b, e := hex.DecodeString(c.Value); e != nil || len(b) != 32 {
		return authsql.Session{}, nil, expired
	}
	return s.loadHash(ctx, sessionHash(c.Value))
}

// Caller holds mu while checking DB state and the process credential together.
func (s *Service) loadHash(ctx context.Context, hash []byte) (authsql.Session, []byte, error) {
	expired := &failure{401, "session_expired"}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return authsql.Session{}, nil, err
	}
	defer func() { _ = tx.Rollback() }()
	session, err := authsql.New(tx).LoadSession(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return session, nil, expired
	}
	if err != nil {
		return session, nil, err
	}
	if err = tx.Commit(); err != nil {
		return session, nil, err
	}
	now := time.Now()
	if !now.Before(session.ExpiresIdle) || !now.Before(session.ExpiresAbs) || (session.ValidUntil.Valid && !now.Before(session.ValidUntil.Time)) {
		s.revoke(session.IDHash, session.AccountID)
		return session, nil, expired
	}
	key, err := s.credentials.Get(reference(session.IDHash, session.AccountID))
	if err != nil {
		s.revoke(session.IDHash, session.AccountID)
		return session, nil, expired
	}
	return session, key, nil
}

// refresh requires mu held; it releases mu for provider I/O and checks the
// original session and scope snapshot again before applying the result.
func (s *Service) refreshOnce(ctx context.Context, r *http.Request, session *authsql.Session, key []byte) error {
	if time.Now().Before(session.ScopeCheckedAt.Add(15 * time.Minute)) {
		return nil
	}
	scope, err := parseScope(session.ScopeInstallations)
	if err != nil {
		s.revoke(session.IDHash, session.AccountID)
		return &failure{403, "scope_revoked"}
	}
	accounts, err := authsql.New(s.db).FindAccounts(ctx, scopeText(scope))
	if err != nil {
		return err
	}
	var list provider.Installations
	s.mu.Unlock()
	err = s.providerCall(ctx, string(key), accounts, func() error {
		var e error
		list, e = s.factory(string(key)).ListInstallations(ctx, provider.Conditional{})
		return e
	})
	s.mu.Lock()
	current, currentKey, loadErr := s.load(ctx, r)
	clear(currentKey)
	if loadErr != nil {
		return loadErr
	}
	if err != nil {
		var pe *provider.Error
		if errors.As(err, &pe) && (pe.Class == provider.KeyInvalid || pe.Class == provider.Unauthorized || pe.Class == provider.Forbidden) {
			s.revoke(session.IDHash, session.AccountID)
		}
		return err
	}
	if !current.ScopeCheckedAt.Equal(session.ScopeCheckedAt) || !bytes.Equal(current.ScopeInstallations, session.ScopeInstallations) {
		return &failure{503, "provider_unavailable"}
	}
	*session = current
	fresh, err := installationScope(list.Items)
	if err != nil || list.NotModified {
		s.revoke(session.IDHash, session.AccountID)
		return &failure{403, "scope_revoked"}
	}
	// New scopes need a fresh login/resolution. Reductions immediately invalidate streams.
	intersection := make([]uuid.UUID, 0, len(scope))
	for _, id := range scope {
		if slices.Contains(fresh, id) {
			intersection = append(intersection, id)
		}
	}
	if len(intersection) == 0 {
		s.revoke(session.IDHash, session.AccountID)
		return &failure{403, "scope_revoked"}
	}
	changed := len(intersection) != len(scope)
	raw, err := json.Marshal(intersection)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if err = authsql.New(s.db).RefreshScope(ctx, authsql.RefreshScopeParams{IDHash: session.IDHash, ScopeInstallations: raw, ScopeCheckedAt: now}); err != nil {
		return err
	}
	session.ScopeInstallations = raw
	session.ScopeCheckedAt = now
	if changed {
		s.liveCache.RevokeContext(hex.EncodeToString(session.IDHash))
		for _, hook := range s.hooks {
			hook(hex.EncodeToString(session.IDHash))
		}
	}
	return nil
}
func (s *Service) activity(ctx context.Context, w http.ResponseWriter, session *authsql.Session, key []byte) error {
	now := time.Now().UTC()
	expires := earliest(now.Add(idle), session.ExpiresAbs)
	if session.ValidUntil.Valid {
		expires = earliest(expires, session.ValidUntil.Time)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := authsql.New(tx)
	current, err := q.LoadSession(ctx, session.IDHash)
	if err != nil {
		return err
	}
	if !now.Before(current.ExpiresIdle) {
		return &failure{401, "session_expired"}
	}
	if err = q.TouchSession(ctx, authsql.TouchSessionParams{IDHash: session.IDHash, LastSeen: now, ExpiresIdle: expires}); err != nil {
		return err
	}
	newHash := session.IDHash
	raw := ""
	if !now.Before(session.RotatedAt.Add(24 * time.Hour)) {
		raw, newHash, err = freshID()
		if err != nil {
			return err
		}
		if err = q.RotateSession(ctx, authsql.RotateSessionParams{IDHash: session.IDHash, IDHash_2: newHash, RotatedAt: now}); err != nil {
			return err
		}
	}
	if err = s.credentials.Put(reference(newHash, session.AccountID), key, expires); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		s.credentials.Delete(reference(newHash, session.AccountID))
		return err
	}
	if raw != "" {
		s.revoke(session.IDHash, session.AccountID)
		session.IDHash = newHash
		session.RotatedAt = now
		cookie(w, raw, session.ExpiresAbs)
	}
	session.ExpiresIdle = expires
	session.LastSeen = now
	return nil
}
func (s *Service) installations(ctx context.Context, session authsql.Session) (map[uuid.UUID]uuid.UUID, error) {
	scope, err := parseScope(session.ScopeInstallations)
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]uuid.UUID{}
	if session.AccountID.Valid {
		rows, e := authsql.New(s.db).ListScopedInstallations(ctx, authsql.ListScopedInstallationsParams{AccountID: session.AccountID.UUID, Scope: scopeText(scope)})
		if e != nil {
			return nil, e
		}
		for _, row := range rows {
			out[row.ID] = row.ExternalUuid
		}
	} else {
		// Conflicting account anchors get session-local opaque LIVE identifiers only.
		for _, external := range scope {
			h := s.verifier(hex.EncodeToString(session.IDHash) + ":" + external.String())
			h[6] = (h[6] & 0x0f) | 0x40
			h[8] = (h[8] & 0x3f) | 0x80
			id, e := uuid.FromBytes(h[:16])
			if e != nil {
				return nil, e
			}
			out[id] = external
		}
	}
	return out, nil
}
func (s *Service) writeMe(w http.ResponseWriter, session authsql.Session) {
	me := gen.Me{Account: gen.Account{Access: "isolated_live"}, SessionExpiresAt: session.ExpiresIdle.UTC()}
	if session.ValidUntil.Valid {
		v := session.ValidUntil.Time.UTC()
		me.ValidUntil = &v
	}
	if session.Authorized && session.AccountID.Valid {
		me.Account = gen.Account{Access: "authorized", Id: &session.AccountID.UUID}
	}
	writeJSON(w, me)
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	if !s.limits.allow(s.clientPeer(r), time.Now()) {
		writeFailure(w, 429, "login_rate_limited", time.Now().Add(10*time.Minute))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	defer func() { _ = r.Body.Close() }()
	var body gen.Login
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		fail(w, 400, "key_invalid")
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		fail(w, 400, "invalid_request")
		return
	}
	if body.ApiKey == nil {
		fail(w, 400, "key_invalid")
		return
	}
	key := normalizeKey(*body.ApiKey)
	body.ApiKey = nil
	if len(key) > 2048 || !keyFormat.MatchString(key) {
		fail(w, 400, "key_invalid")
		return
	}
	select {
	case s.limits.active <- struct{}{}:
		defer func() { <-s.limits.active }()
	default:
		writeFailure(w, 429, "login_rate_limited", time.Now().Add(10*time.Minute))
		return
	}
	q := authsql.New(s.db)
	recovery, err := q.RecoveryUntil(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}
	if time.Now().Before(recovery) {
		writeFailure(w, 429, "provider_rate_limited", recovery)
		return
	}
	verifier := s.verifier(key)
	accounts, err := q.BudgetAccountsForVerifier(r.Context(), authsql.BudgetAccountsForVerifierParams{Version: 1, Verifier: verifier})
	if err != nil {
		respondError(w, err)
		return
	}
	attempts := map[time.Time]int64{}
	scope, validUntil, err := s.validate(r.Context(), key, accounts, attempts)
	if err != nil {
		respondError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var confirmed uuid.NullUUID
	old, oldKey, oldErr := s.load(r.Context(), r)
	defer clear(oldKey)
	if body.ConfirmKeyChange != nil && *body.ConfirmKeyChange {
		if oldErr != nil || !old.Authorized {
			fail(w, 403, "continuity_required")
			return
		}
		s.mu.Unlock()
		oldScope, _, e := s.validate(r.Context(), string(oldKey), []uuid.UUID{old.AccountID.UUID})
		s.mu.Lock()
		if e != nil {
			respondError(w, e)
			return
		}
		current, currentKey, currentErr := s.load(r.Context(), r)
		clear(currentKey)
		if currentErr != nil || !current.Authorized || !bytes.Equal(current.IDHash, old.IDHash) || !bytes.Equal(current.ScopeInstallations, old.ScopeInstallations) {
			fail(w, 403, "continuity_required")
			return
		}
		previous, e := parseScope(old.ScopeInstallations)
		if e != nil || !slices.Equal(oldScope, previous) {
			fail(w, 403, "continuity_required")
			return
		}
		if !slices.Equal(scope, previous) {
			overlaps := slices.ContainsFunc(scope, func(id uuid.UUID) bool { return slices.Contains(previous, id) })
			if !overlaps {
				fail(w, 409, "account_mismatch")
			} else {
				fail(w, 403, "continuity_required")
			}
			return
		}
		confirmed = old.AccountID
	}
	raw, hash, err := freshID()
	if err != nil {
		respondError(w, err)
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	account, authorized, resolved, err := s.resolve(r.Context(), tx, scope, verifier, confirmed)
	if err != nil {
		respondError(w, err)
		return
	}
	// Commit account resolution before budget reconciliation (no nested pool/row lock).
	if err = tx.Commit(); err != nil {
		respondError(w, err)
		return
	}
	if len(accounts) == 0 {
		ids := make([]string, len(resolved))
		for i, id := range resolved {
			ids[i] = id.String()
		}
		if err = s.pre.Reconcile(r.Context(), key, ids, s.budget); err != nil {
			respondError(w, err)
			return
		}
	}
	if len(accounts) > 0 {
		missing := []string{}
		for _, id := range resolved {
			if !slices.Contains(accounts, id) {
				missing = append(missing, id.String())
			}
		}
		if len(missing) > 0 {
			if err = s.budget.Charge(r.Context(), missing, attempts); err != nil {
				respondError(w, err)
				return
			}
		}
	}
	now := time.Now().UTC()
	abs := now.Add(absolute)
	if validUntil.Valid {
		abs = earliest(abs, validUntil.Time)
	}
	expires := earliest(now.Add(idle), abs)
	scopeJSON, err := json.Marshal(scope)
	if err != nil {
		respondError(w, err)
		return
	}
	session := authsql.Session{IDHash: hash, AccountID: account, Authorized: authorized, ScopeInstallations: scopeJSON, CreatedAt: now, RotatedAt: now, LastSeen: now, ExpiresAbs: abs, ExpiresIdle: expires, ScopeCheckedAt: now, ValidUntil: validUntil}
	tx, err = s.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	q = authsql.New(tx)
	err = q.CreateSession(r.Context(), authsql.CreateSessionParams{IDHash: hash, AccountID: account, Authorized: authorized, ScopeInstallations: scopeJSON, CreatedAt: now, ExpiresAbs: abs, ExpiresIdle: expires, ValidUntil: validUntil})
	if err != nil {
		respondError(w, err)
		return
	}
	if authorized && account.Valid && !confirmed.Valid {
		_, err = tx.ExecContext(r.Context(), `UPDATE preferences SET value=jsonb_set(value,'{loginCount}',to_jsonb(COALESCE((value->>'loginCount')::bigint,0)+1)) WHERE account_id=$1`, account.UUID)
		if err != nil {
			respondError(w, err)
			return
		}
	}
	if oldErr == nil {
		if err = q.DeleteSession(r.Context(), old.IDHash); err != nil {
			respondError(w, err)
			return
		}
	}
	if confirmed.Valid {
		if err = s.replaceSyncCredential(r.Context(), tx, confirmed.UUID, []byte(key)); err != nil {
			respondError(w, err)
			return
		}
	}
	if err = s.credentials.Put(reference(hash, account), []byte(key), expires); err != nil {
		respondError(w, err)
		return
	}
	if err = tx.Commit(); err != nil {
		s.credentials.Delete(reference(hash, account))
		respondError(w, err)
		return
	}
	if oldErr == nil {
		s.revoke(old.IDHash, old.AccountID)
	}
	cookie(w, raw, abs)
	if len(resolved) > 1 {
		fail(w, 409, "account_conflict")
		return
	}
	s.writeMe(w, session)
}

func (s *Service) trustedPeer(peer string) bool {
	host, _, err := net.SplitHostPort(peer)
	if err != nil {
		return false
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	for _, prefix := range s.trustedProxies {
		if prefix.Contains(addr.Unmap()) {
			return true
		}
	}
	return false
}
func (s *Service) clientPeer(r *http.Request) string {
	peer := r.RemoteAddr
	if !s.trustedPeer(peer) {
		return peer
	}
	forwarded := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	if len(forwarded) > 32 {
		return peer
	}
	for i := len(forwarded) - 1; i >= 0; i-- {
		if !s.trustedPeer(peer) {
			break
		}
		addr, err := netip.ParseAddr(strings.TrimSpace(forwarded[i]))
		if err != nil {
			return r.RemoteAddr
		}
		peer = net.JoinHostPort(addr.Unmap().String(), "0")
	}
	return peer
}

func (s *Service) logout(ctx context.Context, session authsql.Session) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := authsql.New(tx)
	if err = q.DeleteSession(ctx, session.IDHash); err != nil {
		return err
	}
	if session.AccountID.Valid {
		if err = q.Audit(ctx, authsql.AuditParams{AccountID: session.AccountID.UUID, EventType: "logout"}); err != nil {
			return err
		}
	}
	return tx.Commit()
}
