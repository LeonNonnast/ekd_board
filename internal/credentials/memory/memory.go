// Package memory keeps LIVE credentials encrypted and bound to one session.
package memory

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"sync"
	"time"
)

var ErrUnavailable = errors.New("credential unavailable")

type entry struct {
	ciphertext []byte
	expires    time.Time
	timer      *time.Timer
}
type Store struct {
	mu      sync.Mutex
	aead    cipher.AEAD
	entries map[string]*entry
}

func New() (*Store, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, ErrUnavailable
	}
	block, err := aes.NewCipher(key)
	clear(key)
	if err != nil {
		return nil, ErrUnavailable
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrUnavailable
	}
	return &Store{aead: aead, entries: map[string]*entry{}}, nil
}
func (*Store) String() string   { return "credentials.memory{redacted}" }
func (*Store) GoString() string { return "credentials.memory{redacted}" }

// ref includes the session hash and account; it is authenticated as AAD.
func (s *Store) Put(ref string, key []byte, expires time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries[ref] == nil && len(s.entries) >= 10000 {
		return ErrUnavailable
	}
	if !expires.After(time.Now()) {
		return ErrUnavailable
	}
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return ErrUnavailable
	}
	ciphertext := s.aead.Seal(nonce, nonce, key, []byte(ref))
	if old := s.entries[ref]; old != nil {
		old.timer.Stop()
		clear(old.ciphertext)
	}
	e := &entry{ciphertext: ciphertext, expires: expires}
	s.entries[ref] = e
	e.timer = time.AfterFunc(time.Until(expires), func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.entries[ref] == e {
			clear(e.ciphertext)
			delete(s.entries, ref)
		}
	})
	return nil
}
func (s *Store) Get(ref string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.entries[ref]
	if e == nil {
		return nil, ErrUnavailable
	}
	if !time.Now().Before(e.expires) {
		s.remove(ref)
		return nil, ErrUnavailable
	}
	n := s.aead.NonceSize()
	if len(e.ciphertext) < n {
		return nil, ErrUnavailable
	}
	key, err := s.aead.Open(nil, e.ciphertext[:n], e.ciphertext[n:], []byte(ref))
	if err != nil {
		return nil, ErrUnavailable
	}
	return key, nil
}
func (s *Store) remove(ref string) {
	if e := s.entries[ref]; e != nil {
		e.timer.Stop()
		clear(e.ciphertext)
		delete(s.entries, ref)
	}
}
func (s *Store) Delete(ref string) { s.mu.Lock(); defer s.mu.Unlock(); s.remove(ref) }
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ref := range s.entries {
		s.remove(ref)
	}
}
