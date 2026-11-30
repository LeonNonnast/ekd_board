package live

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

const Interval = 2 * time.Minute
const Heartbeat = 20 * time.Second

// Grant is derived by auth. Check must revalidate scope as needed and fence emit
// against concurrent logout. Neither identifiers nor shared data authorize access.
type Grant struct {
	Account, Installation, External, Session string
	Check                                    func(context.Context, func() error) error
	Fetch                                    func(context.Context) (provider.Data, error)
}
type Event struct {
	Type      string `json:"type"`
	StreamID  string `json:"streamId"`
	*Snapshot `json:",omitempty"`
	Status    string     `json:"status,omitempty"`
	At        *time.Time `json:"at,omitempty"`
	RetryAt   *time.Time `json:"retryAt,omitempty"`
}
type removalReason uint8

const (
	disconnected removalReason = iota
	revoked
	stopped
	slow
)

type subscription struct {
	reason      removalReason
	failure     error
	ctx         context.Context
	cancel      context.CancelFunc
	initialized bool
	grant       Grant
	events      chan Event
	done        chan struct{}
	group       *poller
}
type poller struct {
	attempted   bool
	attemptedAt time.Time
	key         string
	ctx         context.Context
	cancel      context.CancelFunc
	subs        map[*subscription]struct{}
	data        provider.Data
	status      string
	retry       time.Time
	refresh     chan chan Event
}
type Service struct {
	mu     sync.Mutex
	groups map[string]*poller
	closed bool
	wg     sync.WaitGroup
}

func New() *Service { return &Service{groups: map[string]*poller{}} }

// Stop rejects new demand and cancels all streams/I/O without waiting, so the
// HTTP server can stop accepting requests within its own shutdown deadline.
func (s *Service) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for _, p := range s.groups {
		for sub := range p.subs {
			s.remove(sub, stopped, nil)
		}
		p.cancel()
	}
}
func (s *Service) Close() { s.Stop(); s.wg.Wait() }

// Revoke is a short non-reentrant auth hook. No callback into auth occurs here.
func (s *Service) Revoke(session string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.groups {
		for sub := range p.subs {
			if sub.grant.Session == session {
				s.remove(sub, revoked, nil)
			}
		}
	}
}
func (s *Service) remove(sub *subscription, reason removalReason, failure error) {
	p := sub.group
	if _, ok := p.subs[sub]; !ok {
		return
	}
	sub.reason, sub.failure = reason, failure
	delete(p.subs, sub)
	sub.cancel()
	close(sub.done)
	if len(p.subs) == 0 {
		p.cancel()
		if s.groups[p.key] == p {
			delete(s.groups, p.key)
		}
	}
}
func (s *Service) subscribe(g Grant) (*subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("live: stopped")
	}
	key := g.Account + ":" + g.External
	p := s.groups[key]
	if p == nil {
		ctx, cancel := context.WithCancel(context.Background())
		p = &poller{key: key, ctx: ctx, cancel: cancel, subs: map[*subscription]struct{}{}, refresh: make(chan chan Event), status: "provider_unavailable"}
		s.groups[key] = p
		s.wg.Add(1)
		go s.run(p)
	}
	subctx, subcancel := context.WithCancel(context.Background())
	sub := &subscription{ctx: subctx, cancel: subcancel, grant: g, events: make(chan Event, 8), done: make(chan struct{}), group: p}
	p.subs[sub] = struct{}{}
	if p.attempted {
		v := snapshot(g.Installation, p.data)
		sub.events <- Event{Type: "snapshot", Snapshot: &v}
		sub.initialized = true
		sub.events <- s.status(p)
	}
	return sub, nil
}
func (s *Service) unsubscribe(sub *subscription) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remove(sub, disconnected, nil)
}
func (s *Service) status(p *poller) Event {
	now := time.Now().UTC()
	status := p.status
	if status == "fresh" && !p.data.FetchedAt.IsZero() && now.Sub(p.data.FetchedAt) > 15*time.Minute {
		status = "stale"
	}
	var retry *time.Time
	if !p.retry.IsZero() {
		t := p.retry.UTC()
		retry = &t
	}
	return Event{Type: "status", Status: status, At: &now, RetryAt: retry}
}
func (s *Service) broadcast(p *poller, e Event) {
	for sub := range p.subs {
		select {
		case sub.events <- e:
		default:
			s.remove(sub, slow, nil)
		}
	}
}
func (s *Service) poll(p *poller) Event {
	s.mu.Lock()
	if p.ctx.Err() != nil {
		now := time.Now().UTC()
		s.mu.Unlock()
		return Event{Type: "status", Status: "provider_unavailable", At: &now}
	}
	if !p.attemptedAt.IsZero() && time.Since(p.attemptedAt) < time.Second {
		e := s.status(p)
		s.mu.Unlock()
		return e
	}
	if !p.data.FetchedAt.IsZero() && time.Since(p.data.FetchedAt) < Interval {
		e := s.status(p)
		s.mu.Unlock()
		return e
	}
	if time.Now().Before(p.retry) {
		e := s.status(p)
		s.mu.Unlock()
		return e
	}
	grants := make([]Grant, 0, len(p.subs))
	for sub := range p.subs {
		grants = append(grants, sub.grant)
	}
	s.mu.Unlock()
	var d provider.Data
	err := errors.New("live: no demand")
	seen := make(map[string]bool)
	for _, g := range grants {
		if p.ctx.Err() != nil {
			break
		}
		if seen[g.Session] {
			continue
		}
		seen[g.Session] = true
		ctx, cancel := context.WithTimeout(p.ctx, 25*time.Second)
		err = g.Check(ctx, func() error { return nil })
		if err == nil {
			d, err = g.Fetch(ctx)
		}
		cancel()
		if failure := sessionFailure(err); failure != nil {
			s.mu.Lock()
			for sub := range p.subs {
				if sub.grant.Session == g.Session {
					s.remove(sub, revoked, failure)
				}
			}
			s.mu.Unlock()
			continue
		}
		// Account-wide throttling and provider outages must not multiply attempts
		// across credentials. Only a rejected session permits another grant.
		break
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.ctx.Err() != nil {
		now := time.Now().UTC()
		return Event{Type: "status", Status: "provider_unavailable", At: &now}
	}
	p.attempted = true
	p.attemptedAt = time.Now()
	p.retry = time.Time{}
	if err == nil && !d.FetchedAt.IsZero() {
		p.data = d
		p.status = "fresh"

	} else {
		p.status = "provider_unavailable"
		var access *AccessError
		if errors.As(err, &access) && access.Status == "throttled" {
			p.status = "throttled"
			if access.RetryAt != nil {
				p.retry = *access.RetryAt
			}
		}
		var pe *provider.Error
		if errors.As(err, &pe) {
			switch pe.Class {
			case provider.RateLimited:
				p.status = "throttled"
				p.retry = pe.RetryAt
			}
		}
	}
	for sub := range p.subs {
		if err == nil || !sub.initialized {
			kind := "update"
			if !sub.initialized {
				kind = "snapshot"
				sub.initialized = true
			}
			v := snapshot(sub.grant.Installation, p.data)
			select {
			case sub.events <- Event{Type: kind, Snapshot: &v}:
			default:
				s.remove(sub, slow, nil)
			}
		}
	}
	e := s.status(p)
	s.broadcast(p, e)
	return e
}
func (s *Service) delay(p *poller) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, g := range s.groups { // fair indicative rate across active installations of the account
		for sub := range g.subs {
			for ref := range p.subs {
				if sub.grant.Account == ref.grant.Account {
					count++
				}
				break
			}
			break
		}
	}
	if count < 1 {
		count = 1
	}
	d := Interval * time.Duration(count)
	if wait := time.Until(p.retry); wait > d {
		d = wait
	}
	return d
}
func (s *Service) run(p *poller) {
	defer s.wg.Done()
	s.poll(p)
	timer := time.NewTimer(s.delay(p))
	defer timer.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-timer.C:
			s.poll(p)
			timer.Reset(s.delay(p))
		case reply := <-p.refresh:
			e := s.poll(p)
			select {
			case reply <- e:
			default:
			}
			timer.Reset(s.delay(p))
		}
	}
}

// Session-bound failures never become a shared poller status.
func sessionFailure(err error) *AccessError {
	var access *AccessError
	if errors.As(err, &access) && (access.Status == "session_ended" || access.Status == "scope_revoked") {
		return access
	}
	var pe *provider.Error
	if errors.As(err, &pe) {
		switch pe.Class {
		case provider.Unauthorized, provider.KeyInvalid:
			return &AccessError{Status: "session_ended"}
		case provider.Forbidden, provider.NotFound:
			return &AccessError{Status: "scope_revoked"}
		}
	}
	return nil
}
