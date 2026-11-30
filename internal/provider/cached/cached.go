// Package cached composes authorization, bounded RAM caching, singleflight and
// account-wide budget accounting around a credential-bound provider.
package cached

import (
	"container/list"
	"context"
	"errors"
	"sync"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/budget"
	"github.com/LeonNonnast/ekd_board/internal/provider"
)

type Budget interface {
	Reserve(context.Context, string, budget.Priority) (budget.Reservation, error)
	Block429(context.Context, string, time.Time) (time.Time, error)
	Complete(context.Context, string, budget.Reservation) error
}

// Access is server-derived. Context identifies a session or isolated LIVE grant;
// Generation changes on scope/credential changes. Until bounds all private data.
// Authorize must check the caller's current session and scope on EVERY call,
// including hits and again after I/O. Revoke must be called on logout/scope loss.
type Access struct {
	Account, Context string
	Generation       uint64
	Until            time.Time
	Authorize        func(context.Context, string) error
}
type key struct {
	account, access      string
	generation           uint64
	installation, method string
	query                provider.Query
}
type entry struct {
	key     key
	value   any
	expires time.Time
	size    int
}
type flight struct {
	done    chan struct{}
	value   any
	err     error
	invalid bool
}
type Cache struct {
	mu                          sync.Mutex
	entries                     map[key]*list.Element
	lru                         *list.List
	flights                     map[key]*flight
	maxEntries, maxBytes, bytes int
	now                         func() time.Time
	budget                      Budget
}

// New bounds both entry count and retained response bytes. No disk storage,
// timer, background polling or implicit retry is created.
func New(b Budget, maxEntries, maxBytes int) *Cache {
	if b == nil || maxEntries < 1 || maxBytes < 1 {
		panic("cached: invalid configuration")
	}
	return &Cache{entries: map[key]*list.Element{}, lru: list.New(), flights: map[key]*flight{}, maxEntries: maxEntries, maxBytes: maxBytes, now: time.Now, budget: b}
}

type Client struct {
	cache    *Cache
	upstream provider.Provider
	access   Access
	priority budget.Priority
	mu       sync.RWMutex
	revoked  bool
}

func (c *Cache) Bind(upstream provider.Provider, access Access, priority budget.Priority) (*Client, error) {
	if upstream == nil || access.Account == "" || access.Context == "" || access.Generation == 0 || access.Until.IsZero() || access.Authorize == nil || priority > budget.Backfill {
		return nil, errors.New("cached: invalid access")
	}
	return &Client{cache: c, upstream: upstream, access: access, priority: priority}, nil
}

var _ provider.Provider = (*Client)(nil)

func (*Client) String() string   { return "cached.Client{redacted}" }
func (*Client) GoString() string { return "cached.Client{redacted}" }
func (c *Client) authorize(ctx context.Context, id string) error {
	c.mu.RLock()
	revoked := c.revoked
	c.mu.RUnlock()
	if revoked || !c.cache.now().Before(c.access.Until) {
		c.Revoke()
		return &provider.Error{Class: provider.Unauthorized}
	}
	err := c.access.Authorize(ctx, id)
	var pe *provider.Error
	if errors.As(err, &pe) && (pe.Class == provider.Forbidden || pe.Class == provider.Unauthorized || pe.Class == provider.KeyInvalid) {
		c.Revoke()
	}
	return err
}

// Revoke fences in-flight writes and removes bodies AND ETags. All clients of
// the same access context must be revoked by the session/scope owner.
func (c *Client) Revoke() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.revoked = true
	m := c.cache
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, e := range m.entries {
		if k.account == c.access.Account && k.access == c.access.Context {
			m.remove(e)
		}
	}
	for k, f := range m.flights {
		if k.account == c.access.Account && k.access == c.access.Context {
			f.invalid = true
		}
	}
}
func (m *Cache) remove(e *list.Element) {
	v := e.Value.(entry)
	m.bytes -= v.size
	delete(m.entries, v.key)
	m.lru.Remove(e)
}
func (c *Client) request(ctx context.Context, id, method string, q provider.Query, ttl time.Duration, fetch func(context.Context, provider.Conditional) (any, provider.Meta, error)) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := c.authorize(ctx, id); err != nil {
		return nil, err
	}
	k := key{account: c.access.Account, access: c.access.Context, generation: c.access.Generation, installation: id, method: method, query: q}
	m := c.cache
	m.mu.Lock()
	if e := m.entries[k]; e != nil {
		v := e.Value.(entry)
		if m.now().Before(v.expires) {
			m.lru.MoveToFront(e)
			m.mu.Unlock()
			if err := c.authorize(ctx, id); err != nil {
				return nil, err
			}
			return clone(v.value), nil
		}
	}
	if f := m.flights[k]; f != nil {
		m.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-f.done:
		}
		if err := c.authorize(ctx, id); err != nil {
			return nil, err
		}
		return clone(f.value), f.err
	}
	// Bound concurrent distinct requests as well as retained entries.
	if len(m.flights) >= m.maxEntries {
		m.mu.Unlock()
		return nil, &provider.Error{Class: provider.Unavailable}
	}
	f := &flight{done: make(chan struct{})}
	m.flights[k] = f
	var previous any
	var cond provider.Conditional
	if e := m.entries[k]; e != nil {
		previous = e.Value.(entry).value
		cond.ETag = meta(previous).ETag
	}
	m.mu.Unlock()
	value, err := c.fetch(ctx, cond, fetch, previous)
	if authErr := c.authorize(ctx, id); authErr != nil {
		value = nil
		err = authErr
	}
	c.mu.RLock() // Revoke cannot race between the final check and insertion.
	m.mu.Lock()
	if c.revoked || f.invalid {
		value = nil
		err = &provider.Error{Class: provider.Unauthorized}
	}
	if err == nil {
		expires := m.now().Add(ttl)
		if c.access.Until.Before(expires) {
			expires = c.access.Until
		}
		size := sizeOf(value)
		if old := m.entries[k]; old != nil {
			m.remove(old)
		}
		if size <= m.maxBytes {
			for m.lru.Len() >= m.maxEntries || m.bytes+size > m.maxBytes {
				m.remove(m.lru.Back())
			}
			m.entries[k] = m.lru.PushFront(entry{key: k, value: clone(value), expires: expires, size: size})
			m.bytes += size
		}
	}
	f.value = value
	f.err = err
	delete(m.flights, k)
	close(f.done)
	m.mu.Unlock()
	c.mu.RUnlock()
	return clone(value), err
}
func (c *Client) fetch(ctx context.Context, cond provider.Conditional, fetch func(context.Context, provider.Conditional) (any, provider.Meta, error), previous any) (any, error) {
	r, err := c.cache.budget.Reserve(ctx, c.access.Account, c.priority)
	if err != nil {
		return nil, &provider.Error{Class: provider.Unavailable}
	}
	if !r.OK {
		return nil, &provider.Error{Class: provider.RateLimited, RetryAt: r.WaitUntil}
	}
	value, metadata, err := fetch(ctx, cond)
	var pe *provider.Error
	if errors.As(err, &pe) {
		if pe.Class == provider.RateLimited {
			// Persist a received 429 even when the initiating browser canceled.
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			until, blockErr := c.cache.budget.Block429(cleanup, c.access.Account, pe.RetryAt)
			if blockErr != nil {
				return nil, &provider.Error{Class: provider.Unavailable}
			}
			return nil, &provider.Error{Class: provider.RateLimited, RetryAt: until}
		}
		if pe.Class == provider.Unauthorized || pe.Class == provider.Forbidden || pe.Class == provider.KeyInvalid {
			c.Revoke()
		}
	}
	if err != nil {
		return nil, err
	}
	if err = c.cache.budget.Complete(ctx, c.access.Account, r); err != nil {
		return nil, &provider.Error{Class: provider.Unavailable}
	}
	if metadata.NotModified {
		if previous == nil || cond.ETag == "" {
			return nil, &provider.Error{Class: provider.Unavailable}
		}
		value = clone(previous)
		metadata.NotModified = false
		if metadata.ETag == "" {
			metadata.ETag = cond.ETag
		}
		value = withMeta(value, metadata)
	}
	return value, nil
}

// RevokeContext fences and removes all bodies for a session, including clients
// that have already returned. Authorization remains mandatory on every call.
func (m *Cache) RevokeContext(access string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, e := range m.entries {
		if k.access == access {
			m.remove(e)
		}
	}
	for k, f := range m.flights {
		if k.access == access {
			f.invalid = true
		}
	}
}
