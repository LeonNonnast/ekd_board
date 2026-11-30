package cached

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/budget"
	"github.com/LeonNonnast/ekd_board/internal/provider"
)

type fakeBudget struct {
	calls, blocks atomic.Int32
	deny          bool
	failed        bool
}

func (b *fakeBudget) Reserve(context.Context, string, budget.Priority) (budget.Reservation, error) {
	b.calls.Add(1)
	if b.failed {
		return budget.Reservation{}, errors.New("database unavailable")
	}
	return budget.Reservation{OK: !b.deny, WaitUntil: time.Now().Add(time.Hour)}, nil
}
func (b *fakeBudget) Block429(_ context.Context, _ string, at time.Time) (time.Time, error) {
	b.blocks.Add(1)
	return at.Add(time.Minute), nil
}
func (*fakeBudget) Complete(context.Context, string, budget.Reservation) error { return nil }

type fakeProvider struct {
	provider.Provider
	call func(context.Context, provider.Conditional) (provider.Data, error)
}

func (p fakeProvider) Now(ctx context.Context, _ string, c provider.Conditional) (provider.Data, error) {
	return p.call(ctx, c)
}
func (p fakeProvider) History(ctx context.Context, _ string, _ provider.Query, c provider.Conditional) (provider.Data, error) {
	return p.call(ctx, c)
}
func sample(v float64) provider.Data {
	return provider.Data{Meta: provider.Meta{ETag: "synthetic-v1"}, Series: []provider.Series{{Channel: provider.PV, Samples: []provider.Sample{{Value: &v}}}}}
}
func access(account string, until time.Time) Access {
	return Access{Account: account, Context: "session", Generation: 1, Until: until, Authorize: func(context.Context, string) error { return nil }}
}
func bind(t *testing.T, m *Cache, p provider.Provider, a Access) *Client {
	t.Helper()
	c, err := m.Bind(p, a, budget.Live)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func mustNow(t *testing.T, c *Client) provider.Data {
	t.Helper()
	d, err := c.Now(context.Background(), "same-installation", provider.Conditional{})
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func TestTwentyConcurrentRequestsSingleflight(t *testing.T) {
	b := &fakeBudget{}
	m := New(b, 10, 1<<20)
	release := make(chan struct{})
	authorized := make(chan struct{})
	var auth, calls atomic.Int32
	p := fakeProvider{call: func(ctx context.Context, _ provider.Conditional) (provider.Data, error) {
		calls.Add(1)
		select {
		case <-release:
			return sample(1), nil
		case <-ctx.Done():
			return provider.Data{}, ctx.Err()
		}
	}}
	a := access("account-a", time.Now().Add(time.Hour))
	a.Authorize = func(context.Context, string) error {
		if auth.Add(1) == 20 {
			close(authorized)
		}
		return nil
	}
	c := bind(t, m, p, a)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			d, e := c.Now(context.Background(), "same-installation", provider.Conditional{})
			if e != nil || len(d.Series) != 1 {
				t.Error(d, e)
			}
		})
	}
	select {
	case <-authorized:
	case <-time.After(5 * time.Second):
		t.Fatal("requests did not overlap")
	}
	close(release)
	wg.Wait()
	if calls.Load() != 1 || b.calls.Load() != 1 {
		t.Fatalf("upstream %d budget %d", calls.Load(), b.calls.Load())
	}
}
func TestTTLConditionalAndCopies(t *testing.T) {
	now := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	b := &fakeBudget{}
	m := New(b, 10, 1<<20)
	m.now = func() time.Time { return now }
	calls := 0
	p := fakeProvider{call: func(_ context.Context, c provider.Conditional) (provider.Data, error) {
		calls++
		if calls == 1 {
			return sample(42), nil
		}
		if c.ETag != "synthetic-v1" {
			t.Errorf("missing own validator %q", c.ETag)
		}
		return provider.Data{Meta: provider.Meta{NotModified: true, FetchedAt: now}}, nil
	}}
	c := bind(t, m, p, access("a", now.Add(time.Hour)))
	first := mustNow(t, c)
	*first.Series[0].Samples[0].Value = 999
	if got := *mustNow(t, c).Series[0].Samples[0].Value; got != 42 {
		t.Fatal("cache mutated", got)
	}
	now = now.Add(2 * time.Minute)
	got := mustNow(t, c)
	if got.NotModified || !got.FetchedAt.Equal(now) || *got.Series[0].Samples[0].Value != 42 || b.calls.Load() != 2 {
		t.Fatal(got, b.calls.Load())
	}
	c.Revoke()
	if len(m.entries) != 0 {
		t.Fatal("logout retained data/validator")
	}
	if _, e := c.Now(context.Background(), "same-installation", provider.Conditional{}); e == nil {
		t.Fatal("revoked hit")
	}
}
func TestTenantScopeIsolationAndInFlightRevocation(t *testing.T) {
	b := &fakeBudget{}
	m := New(b, 10, 1<<20)
	until := time.Now().Add(time.Hour)
	a := bind(t, m, fakeProvider{call: func(context.Context, provider.Conditional) (provider.Data, error) { return sample(11), nil }}, access("a", until))
	_ = mustNow(t, a)
	a.Revoke()
	var calls atomic.Int32
	other := bind(t, m, fakeProvider{call: func(_ context.Context, c provider.Conditional) (provider.Data, error) {
		calls.Add(1)
		if c.ETag != "" {
			t.Error("foreign ETag")
		}
		return sample(22), nil
	}}, access("b", until))
	if got := *mustNow(t, other).Series[0].Samples[0].Value; got != 22 || calls.Load() != 1 {
		t.Fatal("cross-tenant data", got)
	}
	// Same account/context but a new scope generation cannot use the old body.
	updated := access("b", until)
	updated.Generation = 2
	next := bind(t, m, fakeProvider{call: func(_ context.Context, c provider.Conditional) (provider.Data, error) {
		if c.ETag != "" {
			t.Error("old scope validator")
		}
		return sample(33), nil
	}}, updated)
	if got := *mustNow(t, next).Series[0].Samples[0].Value; got != 33 {
		t.Fatal(got)
	}
	started, release := make(chan struct{}), make(chan struct{})
	finished := make(chan error, 1)
	running := bind(t, m, fakeProvider{call: func(context.Context, provider.Conditional) (provider.Data, error) {
		close(started)
		<-release
		return sample(99), nil
	}}, access("running", until))
	go func() {
		_, err := running.Now(context.Background(), "same-installation", provider.Conditional{})
		finished <- err
	}()
	<-started
	running.Revoke()
	close(release)
	if err := <-finished; err == nil {
		t.Fatal("late response escaped revocation")
	}
	for k := range m.entries {
		if k.account == "running" {
			t.Fatal("late response cached")
		}
	}
}
func TestAuthorizationOnHitsAndLRUBounds(t *testing.T) {
	b := &fakeBudget{}
	m := New(b, 1, 1<<20)
	allowed := true
	p := fakeProvider{call: func(context.Context, provider.Conditional) (provider.Data, error) { return sample(1), nil }}
	a := access("a", time.Now().Add(time.Hour))
	a.Authorize = func(context.Context, string) error {
		if !allowed {
			return &provider.Error{Class: provider.Forbidden}
		}
		return nil
	}
	c := bind(t, m, p, a)
	_ = mustNow(t, c)
	allowed = false
	if _, err := c.Now(context.Background(), "same-installation", provider.Conditional{}); err == nil {
		t.Fatal("cache bypassed authorization")
	}
	other := bind(t, m, p, access("b", a.Until))
	_ = mustNow(t, other)
	if len(m.entries) != 1 || m.lru.Len() != 1 {
		t.Fatal("LRU count exceeded")
	}
	small := New(b, 10, 1)
	tiny := bind(t, small, p, access("c", a.Until))
	_ = mustNow(t, tiny)
	if len(small.entries) != 0 || small.bytes != 0 {
		t.Fatal("oversize entry retained")
	}
}
func Test429AndBudgetFailure(t *testing.T) {
	for _, mode := range []string{"429", "denied", "db-failed"} {
		t.Run(mode, func(t *testing.T) {
			b := &fakeBudget{deny: mode == "denied", failed: mode == "db-failed"}
			m := New(b, 10, 1<<20)
			var calls atomic.Int32
			c := bind(t, m, fakeProvider{call: func(context.Context, provider.Conditional) (provider.Data, error) {
				calls.Add(1)
				return provider.Data{}, &provider.Error{Class: provider.RateLimited, RetryAt: time.Now().Add(time.Hour)}
			}}, access("a", time.Now().Add(time.Hour)))
			_, err := c.Now(context.Background(), "same-installation", provider.Conditional{})
			var pe *provider.Error
			if !errors.As(err, &pe) {
				t.Fatal(err)
			}
			if mode == "429" {
				if b.blocks.Load() != 1 || pe.RetryAt.IsZero() {
					t.Fatal("429 not persisted")
				}
			} else if calls.Load() != 0 {
				t.Fatal("budget bypassed")
			}
		})
	}
}
func TestHistoryTTLs(t *testing.T) {
	now := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	m := New(&fakeBudget{}, 10, 1<<20)
	m.now = func() time.Time { return now }
	var calls atomic.Int32
	c := bind(t, m, fakeProvider{call: func(context.Context, provider.Conditional) (provider.Data, error) {
		calls.Add(1)
		return sample(1), nil
	}}, access("a", now.Add(2*time.Hour)))
	q := provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: "2026-11-30", Resolution: "60m"}
	for _, advance := range []time.Duration{0, 4 * time.Minute, time.Minute} {
		now = now.Add(advance)
		if _, e := c.History(context.Background(), "id", q, provider.Conditional{}); e != nil {
			t.Fatal(e)
		}
	}
	if calls.Load() != 2 {
		t.Fatal("current day TTL", calls.Load())
	}
	q.LocalDate = "2026-11-29"
	_, _ = c.History(context.Background(), "id", q, provider.Conditional{})
	now = now.Add(30 * time.Minute)
	_, _ = c.History(context.Background(), "id", q, provider.Conditional{})
	if calls.Load() != 3 {
		t.Fatal("completed period was not reused", calls.Load())
	}
}

func TestLRUEvictsLeastRecent(t *testing.T) {
	m := New(&fakeBudget{}, 2, 1<<20)
	p := fakeProvider{call: func(context.Context, provider.Conditional) (provider.Data, error) { return sample(1), nil }}
	c := bind(t, m, p, access("a", time.Now().Add(time.Hour)))
	for _, id := range []string{"first", "second", "first", "third"} {
		if _, err := c.Now(context.Background(), id, provider.Conditional{}); err != nil {
			t.Fatal(err)
		}
	}
	for k := range m.entries {
		if k.installation == "second" {
			t.Fatal("least recently used entry retained")
		}
	}
	if len(m.entries) != 2 {
		t.Fatal(len(m.entries))
	}
}

func TestCanceledWaiterDoesNotCancelLeader(t *testing.T) {
	m := New(&fakeBudget{}, 10, 1<<20)
	started, release := make(chan struct{}), make(chan struct{})
	c := bind(t, m, fakeProvider{call: func(context.Context, provider.Conditional) (provider.Data, error) {
		close(started)
		<-release
		return sample(1), nil
	}}, access("a", time.Now().Add(time.Hour)))
	result := make(chan error, 1)
	go func() { _, err := c.Now(context.Background(), "id", provider.Conditional{}); result <- err }()
	<-started
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Now(ctx, "id", provider.Conditional{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	close(release)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}
