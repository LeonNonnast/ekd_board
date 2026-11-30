package budget

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"sync"
	"time"
)

type preEntry struct {
	last    time.Time
	used    map[time.Time]int64
	pending map[time.Time]int64
}

// Prelogin holds only process-secret HMACs, never keys or account identities.
// A single instance must be shared by all login handlers in the server process.
type Prelogin struct {
	mu       sync.Mutex
	secret   [32]byte
	entries  map[[32]byte]*preEntry
	now      func() time.Time
	capacity int
}

func NewPrelogin() (*Prelogin, error) {
	p := &Prelogin{entries: make(map[[32]byte]*preEntry), now: time.Now, capacity: 10000}
	if _, err := rand.Read(p.secret[:]); err != nil {
		return nil, errors.New("budget: process secret unavailable")
	}
	return p, nil
}
func (p *Prelogin) fingerprint(key string) [32]byte {
	h := hmac.New(sha256.New, p.secret[:])
	_, _ = h.Write([]byte(key))
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}
func (p *Prelogin) Reserve(ctx context.Context, key string) (Reservation, error) {
	if err := ctx.Err(); err != nil {
		return Reservation{}, err
	}
	if key == "" {
		return Reservation{}, errors.New("budget: missing credential")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	start := bucket(now)
	for k, e := range p.entries {
		if !e.last.Add(time.Hour).After(now) {
			delete(p.entries, k)
		}
	}
	fp := p.fingerprint(key)
	e := p.entries[fp]
	if e == nil {
		if len(p.entries) >= p.capacity {
			return Reservation{WaitUntil: now.Add(time.Minute)}, nil
		}
		e = &preEntry{used: map[time.Time]int64{}, pending: map[time.Time]int64{}}
		p.entries[fp] = e
	}
	e.last = now
	var total int64
	for b, n := range e.used {
		if b.Before(start.Add(-3 * Bucket)) {
			delete(e.used, b)
			delete(e.pending, b)
		} else {
			total += n
		}
	}
	if total >= 50 {
		wait := start.Add(4 * Bucket)
		for b := range e.used {
			if b.Add(4 * Bucket).Before(wait) {
				wait = b.Add(4 * Bucket)
			}
		}
		return Reservation{WaitUntil: wait}, nil
	}
	e.used[start]++
	e.pending[start]++
	return Reservation{OK: true}, nil
}

// Reconcile must finish after account resolution and before any further I/O.
// Charge is atomic across accounts; a failed charge leaves pending attempts intact.
// The short mutex/DB critical section also prevents duplicate parallel transfers.
func (p *Prelogin) Reconcile(ctx context.Context, key string, accounts []string, store *Store) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	e := p.entries[p.fingerprint(key)]
	if e == nil {
		return errors.New("budget: prelogin attempts expired")
	}
	if err := store.Charge(ctx, accounts, e.pending); err != nil {
		return err
	}
	clear(e.pending)
	return nil
}
func (*Prelogin) String() string   { return "budget.Prelogin{redacted}" }
func (*Prelogin) GoString() string { return "budget.Prelogin{redacted}" }
