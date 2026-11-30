package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"net"
	"net/netip"
	"sync"
	"time"
)

type bucket struct {
	start time.Time
	count int
}
type limits struct {
	mu     sync.Mutex
	secret [32]byte
	ips    map[[32]byte]bucket
	global bucket
	active chan struct{}
}

func newLimits() (*limits, error) {
	l := &limits{ips: map[[32]byte]bucket{}, active: make(chan struct{}, 2)}
	_, err := rand.Read(l.secret[:])
	return l, err
}
func (l *limits) allow(peer string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	// peer is resolved by clientPeer; forwarded IPs require configured trusted proxies.
	host, _, err := net.SplitHostPort(peer)
	if err != nil {
		return false
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	h := hmac.New(sha256.New, l.secret[:])
	_, _ = h.Write([]byte(addr.Unmap().String()))
	var fp [32]byte
	copy(fp[:], h.Sum(nil))
	for k, b := range l.ips {
		if !now.Before(b.start.Add(10 * time.Minute)) {
			delete(l.ips, k)
		}
	}
	b := l.ips[fp]
	if b.start.IsZero() {
		if len(l.ips) >= 10000 {
			return false
		}
		b.start = now
	}
	if !now.Before(l.global.start.Add(time.Minute)) {
		l.global = bucket{start: now}
	}
	b.count++
	l.ips[fp] = b
	l.global.count++
	return b.count <= 5 && l.global.count <= 30
}
