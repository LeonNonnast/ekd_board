package auth

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	authsql "github.com/LeonNonnast/ekd_board/internal/auth/gen"
	"github.com/LeonNonnast/ekd_board/internal/budget"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/cached"
	"github.com/google/uuid"
)

// LiveGrant exposes no credential. Check fences each emission under the same
// mutex as logout/rotation, and refreshes the caller's own scope before use.
func (s *Service) LiveGrant(r *http.Request, id string) (live.Grant, error) {
	return s.dataGrant(r, id, nil)
}

func (s *Service) dataGrant(r *http.Request, id string, query *provider.Query) (live.Grant, error) {
	access, ok := FromContext(r.Context())
	internal, err := uuid.Parse(id)
	if !ok || err != nil {
		return live.Grant{}, errors.New("live: no access")
	}
	external, ok := access.Installations[internal]
	if !ok {
		return live.Grant{}, errors.New("live: no scope")
	}
	hash, err := hex.DecodeString(access.SessionHash)
	if err != nil {
		return live.Grant{}, err
	}
	account := access.AccountID.UUID.String()
	if !access.AccountID.Valid {
		account = "isolated:" + access.SessionHash
	}
	g := live.Grant{Account: account, Installation: id, External: external.String(), Session: access.SessionHash}
	check := func(ctx context.Context, emit func() error) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		session, key, e := s.loadHash(ctx, hash)
		defer clear(key)
		if e != nil {
			var f *failure
			if errors.As(e, &f) && f.status == 401 {
				return &live.AccessError{Status: "session_ended"}
			}
			return &live.AccessError{Status: "provider_unavailable"}
		}
		if e = s.refresh(ctx, r.WithContext(ctx), &session, key); e != nil {
			var limited *throttled
			if errors.As(e, &limited) {
				at := limited.until.UTC()
				return &live.AccessError{Status: "throttled", RetryAt: &at}
			}
			var pe *provider.Error
			if errors.As(e, &pe) {
				switch pe.Class {
				case provider.RateLimited:
					at := pe.RetryAt.UTC()
					return &live.AccessError{Status: "throttled", RetryAt: &at}
				case provider.Unauthorized, provider.Forbidden, provider.KeyInvalid:
					return &live.AccessError{Status: "session_ended"}
				}
			}
			var f *failure
			if errors.As(e, &f) && f.code == "scope_revoked" {
				return &live.AccessError{Status: "scope_revoked"}
			}
			return &live.AccessError{Status: "provider_unavailable"}
		}
		ids, e := s.installations(ctx, session)
		if e != nil {
			return &live.AccessError{Status: "provider_unavailable"}
		}
		if ids[internal] != external {
			return &live.AccessError{Status: "scope_revoked"}
		}
		return emit()
	}
	g.Check = check
	priority := budget.Live
	if query != nil {
		priority = budget.History
	}
	fetch := func(ctx context.Context, p provider.Provider, cond provider.Conditional) (provider.Data, error) {
		if query != nil {
			return p.History(ctx, external.String(), *query, cond)
		}
		return p.Now(ctx, external.String(), cond)
	}
	g.Fetch = func(ctx context.Context) (data provider.Data, fetchErr error) {

		if e := check(ctx, func() error { return nil }); e != nil {
			return provider.Data{}, e
		}
		s.mu.Lock()
		session, key, e := s.loadHash(ctx, hash)
		s.mu.Unlock()
		defer clear(key)
		if e != nil {
			return provider.Data{}, &provider.Error{Class: provider.Unauthorized}
		}
		// Includes isolated LIVE, whose direct provider path bypasses the cache.
		defer func() {
			var pe *provider.Error
			if errors.As(fetchErr, &pe) && (pe.Class == provider.Unauthorized || pe.Class == provider.Forbidden || pe.Class == provider.KeyInvalid) {
				s.mu.Lock()
				s.revoke(hash, access.AccountID)
				s.mu.Unlock()
			}
		}()
		if !session.AccountID.Valid {
			// Conflicting account anchors must all pay; never share their cache/data.
			scope, e := parseScope(session.ScopeInstallations)
			if e != nil {
				return provider.Data{}, e
			}
			accounts, e := authsql.New(s.db).FindAccounts(ctx, scopeText(scope))
			if e != nil {
				return provider.Data{}, e
			}
			var d provider.Data
			e = s.providerCallWithPriority(ctx, string(key), accounts, priority, func() error {
				var e error
				d, e = fetch(ctx, s.factory(string(key)), provider.Conditional{})
				return e
			})
			var limited *throttled
			if errors.As(e, &limited) {
				e = &provider.Error{Class: provider.RateLimited, RetryAt: limited.until}
			}
			return d, e
		}
		client, e := s.liveCache.Bind(s.factory(string(key)), cached.Access{Account: account, Context: access.SessionHash, Generation: 1, Until: earliest(session.ExpiresIdle, session.ExpiresAbs), Authorize: func(ctx context.Context, _ string) error { return check(ctx, func() error { return nil }) }}, priority)
		if e != nil {
			return provider.Data{}, e
		}
		return fetch(ctx, client, provider.Conditional{})
	}
	return g, nil
}

// refresh is called with mu held. Same-session scope checks share one paid
// request. Other credentials still require their own provider authorization.
type scopeFlight struct {
	done chan struct{}
	err  error
}

func (s *Service) refresh(ctx context.Context, r *http.Request, session *authsql.Session, key []byte) error {
	if time.Now().Before(session.ScopeCheckedAt.Add(15 * time.Minute)) {
		return nil
	}
	id := hex.EncodeToString(session.IDHash)
	if f := s.scopeFlights[id]; f != nil {
		s.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-f.done:
		}
		s.mu.Lock()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if f.err != nil {
			return f.err
		}
		current, k, e := s.loadHash(ctx, session.IDHash)
		clear(k)
		if e == nil {
			*session = current
		}
		return e
	}
	if s.scopeFlights == nil {
		s.scopeFlights = map[string]*scopeFlight{}
	}
	f := &scopeFlight{done: make(chan struct{})}
	s.scopeFlights[id] = f
	f.err = s.refreshOnce(ctx, r, session, key)
	delete(s.scopeFlights, id)
	close(f.done)
	return f.err
}
