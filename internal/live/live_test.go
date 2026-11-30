package live

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

func grant(calls *atomic.Int32) Grant {
	return Grant{Account: "account", Installation: "internal", External: "external", Session: "session", Check: func(_ context.Context, f func() error) error { return f() }, Fetch: func(context.Context) (provider.Data, error) {
		calls.Add(1)
		return provider.Data{Meta: provider.Meta{FetchedAt: time.Now()}}, nil
	}}
}
func TestLiveFiveTabsStopAndReconnect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		subs := make([]*subscription, 5)
		for i := range subs {
			var err error
			subs[i], err = s.subscribe(grant(&calls))
			if err != nil {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		if calls.Load() != 1 {
			t.Fatalf("initial calls %d", calls.Load())
		}
		for _, sub := range subs {
			if e := <-sub.events; e.Type != "snapshot" {
				t.Fatal(e.Type)
			}
		}
		time.Sleep(Interval)
		synctest.Wait()
		if calls.Load() != 2 {
			t.Fatalf("interval calls %d", calls.Load())
		}
		for _, sub := range subs {
			s.unsubscribe(sub)
		}
		time.Sleep(10 * Interval)
		synctest.Wait()
		if calls.Load() != 2 || len(s.groups) != 0 {
			t.Fatal("poller survived last tab")
		}
		sub, err := s.subscribe(grant(&calls))
		if err != nil {
			t.Fatal(err)
		}
		if e := <-sub.events; e.Type != "snapshot" {
			t.Fatal("reconnect replayed an update")
		}
		synctest.Wait()
		if calls.Load() != 3 {
			t.Fatal("reconnect did not fetch")
		}
	})
}
func TestLiveThrottlePreservesValuesAndRefreshWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		fetch := g.Fetch
		g.Fetch = func(ctx context.Context) (provider.Data, error) {
			if calls.Load() > 0 {
				calls.Add(1)
				return provider.Data{}, &provider.Error{Class: provider.RateLimited, RetryAt: time.Now().Add(30 * time.Minute)}
			}
			return fetch(ctx)
		}
		sub, _ := s.subscribe(g)
		synctest.Wait()
		old := sub.group.data.FetchedAt
		// Drain so the test is not a slow consumer.
		for len(sub.events) > 0 {
			<-sub.events
		}
		time.Sleep(Interval)
		synctest.Wait()
		if calls.Load() != 2 || sub.group.status != "throttled" || sub.group.data.FetchedAt != old {
			t.Fatal("429 lost values or state")
		}
		for range 5 {
			s.poll(sub.group)
		}
		if calls.Load() != 2 {
			t.Fatal("manual refresh bypassed pause")
		}
	})
}
func TestLiveSlowConsumerAndInflightCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		canceled := make(chan struct{})
		g.Fetch = func(ctx context.Context) (provider.Data, error) {
			<-ctx.Done()
			close(canceled)
			return provider.Data{}, ctx.Err()
		}
		sub, _ := s.subscribe(g)
		synctest.Wait()
		s.unsubscribe(sub)
		synctest.Wait()
		select {
		case <-canceled:
		default:
			t.Fatal("last disconnect did not cancel I/O")
		}
		sub, _ = s.subscribe(grant(&calls))
		synctest.Wait()
		s.mu.Lock()
		for range 12 {
			s.broadcast(sub.group, Event{Type: "status"})
		}
		s.mu.Unlock()
		select {
		case <-sub.done:
		default:
			t.Fatal("unbounded slow client")
		}
	})
}
func TestSSEHeartbeatMonotoneIDsLogoutAndShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		var calls atomic.Int32
		g := grant(&calls)
		var ended atomic.Bool
		g.Check = func(_ context.Context, emit func() error) error {
			if ended.Load() {
				return &AccessError{Status: "session_ended"}
			}
			return emit()
		}
		r := httptest.NewRequest("GET", "/", nil)
		w := newStreamRecorder()
		done := make(chan struct{})
		go func() { s.serve(w, r, g); close(done) }()
		synctest.Wait()
		time.Sleep(Heartbeat)
		synctest.Wait()
		ended.Store(true)
		s.Revoke(g.Session)
		synctest.Wait()
		<-done
		s.Close()
		body := w.Body.String()
		if !strings.Contains(body, "event: heartbeat") || !strings.Contains(body, `"status":"session_ended"`) {
			t.Fatal(body)
		}
		var last uint64
		for _, line := range strings.Split(body, "\n") {
			if strings.HasPrefix(line, "data: ") {
				var e struct {
					StreamID string `json:"streamId"`
				}
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &e); err != nil {
					t.Fatal(err)
				}
				last++
				if e.StreamID != strconv.FormatUint(last, 10) {
					t.Fatal("non-monotone stream ID")
				}
			}
		}
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("private SSE cached")
		}
		ended.Store(false)
		// Closing a service must wake an otherwise idle stream immediately.
		s = New()
		w = newStreamRecorder()
		done = make(chan struct{})
		go func() { s.serve(w, r, g); close(done) }()
		synctest.Wait()
		s.Close()
		synctest.Wait()
		<-done
		if strings.Contains(w.Body.String(), `"status":"session_ended"`) {
			t.Fatal(w.Body.String())
		}
	})
}

func TestLiveDifferentKeysSharePollerAndAccountsStaySeparate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		first := grant(&calls)
		second := first
		second.Session = "other-session"
		a, _ := s.subscribe(first)
		b, _ := s.subscribe(second)
		synctest.Wait()
		if a.group != b.group || calls.Load() != 1 {
			t.Fatal("same account/installation was polled per key")
		}
		second.Account = "another-account"
		c, _ := s.subscribe(second)
		synctest.Wait()
		if c.group == a.group || calls.Load() != 2 {
			t.Fatal("cross-tenant coalescing")
		}
		s.Revoke(first.Session)
		synctest.Wait()
		select {
		case <-a.done:
		default:
			t.Fatal("session not removed")
		}
		select {
		case <-b.done:
			t.Fatal("another session was revoked")
		default:
		}
	})
}

func TestLiveMultiInstallationDelayAndThrottleReconnect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		a, _ := s.subscribe(g)
		for i := range 2 {
			g.External = strconv.Itoa(i)
			g.Installation = g.External
			if _, err := s.subscribe(g); err != nil {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		if got := s.delay(a.group); got != 6*time.Minute {
			t.Fatal(got)
		}
		// A new connection during a long rate-limit pause still receives snapshot +
		// status immediately, including when there has never been a usable value.
		s = New()
		defer s.Close()
		g.Account = "limited"
		g.Fetch = func(context.Context) (provider.Data, error) {
			return provider.Data{}, &provider.Error{Class: provider.RateLimited, RetryAt: time.Now().Add(time.Hour)}
		}
		sub, _ := s.subscribe(g)
		synctest.Wait()
		sub2, _ := s.subscribe(g)
		e := <-sub2.events
		if e.Type != "snapshot" || e.FetchedAt != nil {
			t.Fatal(e)
		}
		e = <-sub2.events
		if e.Status != "throttled" || e.RetryAt == nil {
			t.Fatal(e)
		}
		s.unsubscribe(sub)
	})
}

func TestSSEStaleAndScopeLossFenceQueuedValues(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		fetch := g.Fetch
		g.Fetch = func(ctx context.Context) (provider.Data, error) {
			if calls.Load() > 0 {
				return provider.Data{}, &provider.Error{Class: provider.RateLimited, RetryAt: time.Now().Add(time.Hour)}
			}
			return fetch(ctx)
		}
		revoked := false
		g.Check = func(_ context.Context, f func() error) error {
			if revoked {
				return &AccessError{Status: "scope_revoked"}
			}
			return f()
		}
		w := newStreamRecorder()
		done := make(chan struct{})
		go func() { s.serve(w, httptest.NewRequest("GET", "/", nil), g); close(done) }()
		synctest.Wait()
		time.Sleep(16 * time.Minute)
		synctest.Wait()
		if !strings.Contains(w.Body.String(), `"status":"stale"`) || !strings.Contains(w.Body.String(), `"status":"throttled"`) {
			t.Fatal("missing stale/rate-limited status")
		}
		before := strings.Count(w.Body.String(), `"type":"update"`)
		revoked = true
		s.Revoke(g.Session)
		synctest.Wait()
		<-done
		if !strings.Contains(w.Body.String(), `"status":"scope_revoked"`) || strings.Count(w.Body.String(), `"type":"update"`) != before {
			t.Fatal("scope loss leaked data or wrong terminal state")
		}
	})
}

func TestLiveRefreshCoalescesFirstFailedAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		g.Fetch = func(context.Context) (provider.Data, error) {
			calls.Add(1)
			return provider.Data{}, &provider.Error{Class: provider.Unavailable}
		}
		w := newStreamRecorder()
		s.refresh(w, httptest.NewRequest("POST", "/", nil), g)
		if calls.Load() != 1 || !strings.Contains(w.Body.String(), `"status":"provider_unavailable"`) {
			t.Fatalf("calls %d response %s", calls.Load(), w.Body.String())
		}
	})
}

func TestSSELogoutCancelsRunningScopeCheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		var blocked atomic.Bool
		var ended atomic.Bool
		g.Check = func(ctx context.Context, f func() error) error {
			if ended.Load() {
				return &AccessError{Status: "session_ended"}
			}
			if blocked.Load() {
				<-ctx.Done()
				return ctx.Err()
			}
			return f()
		}
		done := make(chan struct{})
		w := newStreamRecorder()
		go func() { s.serve(w, httptest.NewRequest("GET", "/", nil), g); close(done) }()
		synctest.Wait()
		blocked.Store(true)
		time.Sleep(Heartbeat)
		synctest.Wait()
		ended.Store(true)
		s.Revoke(g.Session)
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Fatal("logout waited for scope timeout")
		}
		if !strings.Contains(w.Body.String(), `"status":"session_ended"`) {
			t.Fatal(w.Body.String())
		}
	})
}

// Production uses net/http's deadline implementation. This recorder models it
// without a socket for deterministic stream tests.
type streamRecorder struct{ *httptest.ResponseRecorder }

func newStreamRecorder() *streamRecorder                 { return &streamRecorder{httptest.NewRecorder()} }
func (*streamRecorder) SetWriteDeadline(time.Time) error { return nil }

func TestSSERemovalDoesNotInventLogout(t *testing.T) {
	for _, reason := range []removalReason{stopped, slow, revoked} {
		synctest.Test(t, func(t *testing.T) {
			s := New()
			defer s.Close()
			var calls atomic.Int32
			g := grant(&calls)
			w := newStreamRecorder()
			done := make(chan struct{})
			go func() { s.serve(w, httptest.NewRequest("GET", "/", nil), g); close(done) }()
			synctest.Wait()
			s.mu.Lock()
			for _, p := range s.groups {
				for sub := range p.subs {
					s.remove(sub, reason, nil)
				}
			}
			s.mu.Unlock()
			synctest.Wait()
			<-done
			if !strings.Contains(w.Body.String(), "event: snapshot") || strings.Contains(w.Body.String(), `"status":"session_ended"`) {
				t.Fatalf("reason %d: %s", reason, w.Body.String())
			}
		})
	}
}

func TestLiveSessionFailureUsesAnotherGrant(t *testing.T) {
	for _, class := range []provider.ErrorClass{provider.Unauthorized, provider.KeyInvalid, provider.Forbidden} {
		synctest.Test(t, func(t *testing.T) {
			s := New()
			defer s.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p := &poller{ctx: ctx, cancel: cancel, subs: map[*subscription]struct{}{}}
			var calls atomic.Int32
			var rejected *subscription
			// Exercise either map order: the first selected credential is rejected;
			// the other remains authorized and supplies the same account's values.
			for _, session := range []string{"first", "second"} {
				g := grant(&calls)
				g.Session = session
				subctx, subcancel := context.WithCancel(ctx)
				sub := &subscription{ctx: subctx, cancel: subcancel, group: p, done: make(chan struct{}), events: make(chan Event, 8)}
				g.Fetch = func(context.Context) (provider.Data, error) {
					if calls.Add(1) == 1 {
						rejected = sub
						return provider.Data{}, &provider.Error{Class: class}
					}
					return provider.Data{Meta: provider.Meta{FetchedAt: time.Now()}}, nil
				}
				sub.grant = g
				p.subs[sub] = struct{}{}
			}
			e := s.poll(p)
			if e.Status != "fresh" || calls.Load() != 2 || len(p.subs) != 1 {
				t.Fatalf("event %+v calls %d subs %d", e, calls.Load(), len(p.subs))
			}
			select {
			case <-rejected.done:
			default:
				t.Fatal("rejected credential still subscribed")
			}
			for sub := range p.subs {
				select {
				case <-sub.done:
					t.Fatal("valid session revoked")
				default:
				}
				for len(sub.events) > 0 {
					e := <-sub.events
					if e.Status == "session_ended" || e.Status == "scope_revoked" {
						t.Fatal(e)
					}
				}
			}
		})
	}
}

func TestLiveAccessThrottleRetainsRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		var checks atomic.Int32
		retry := time.Now().Add(time.Hour)
		g.Check = func(context.Context, func() error) error {
			checks.Add(1)
			return fmt.Errorf("scope check: %w", &AccessError{Status: "throttled", RetryAt: &retry})
		}
		sub, _ := s.subscribe(g)
		synctest.Wait()
		e := s.poll(sub.group)
		if e.Status != "throttled" || e.RetryAt == nil || !e.RetryAt.Equal(retry) {
			t.Fatal(e)
		}
		time.Sleep(3 * Interval)
		s.poll(sub.group)
		if checks.Load() != 1 || calls.Load() != 0 {
			t.Fatal("scope throttle bypassed")
		}
		time.Sleep(time.Until(retry))
		synctest.Wait()
		if checks.Load() != 2 {
			t.Fatal("retry did not resume")
		}
	})
}

func TestLiveCanceledPollAndRefreshAreNotLogout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		g.Fetch = func(ctx context.Context) (provider.Data, error) { <-ctx.Done(); return provider.Data{}, ctx.Err() }
		w := httptest.NewRecorder()
		done := make(chan struct{})
		go func() { s.refresh(w, httptest.NewRequest("POST", "/", nil), g); close(done) }()
		synctest.Wait()
		var p *poller
		s.mu.Lock()
		for _, group := range s.groups {
			p = group
		}
		s.mu.Unlock()
		s.Stop()
		synctest.Wait()
		<-done
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("refresh status %d", w.Code)
		}
		if e := s.poll(p); e.Status != "provider_unavailable" {
			t.Fatal(e)
		}
	})
}

type blockedStreamWriter struct {
	*streamRecorder
	deadline time.Time
}

func (w *blockedStreamWriter) SetWriteDeadline(at time.Time) error { w.deadline = at; return nil }
func (w *blockedStreamWriter) Write([]byte) (int, error) {
	time.Sleep(time.Until(w.deadline))
	return 0, os.ErrDeadlineExceeded
}
func TestSSEBlockedWriteBoundsAuthFence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		defer s.Close()
		var calls atomic.Int32
		g := grant(&calls)
		g.Check = func(_ context.Context, emit func() error) error {
			start := time.Now()
			err := emit()
			if time.Since(start) > 100*time.Millisecond {
				t.Error("auth fence held too long")
			}
			return err
		}
		w := &blockedStreamWriter{streamRecorder: newStreamRecorder()}
		s.serve(w, httptest.NewRequest("GET", "/", nil), g)
		if w.deadline.IsZero() {
			t.Fatal("write had no deadline")
		}
	})
}
