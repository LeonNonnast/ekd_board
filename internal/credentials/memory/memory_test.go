package memory

import (
	"bytes"
	"testing"
	"time"
)

func TestLiveCredentialExpiryAndRestart(t *testing.T) {
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	secret := []byte("synthetic credential")
	if err = s.Put("session:tenant", secret, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(s.entries["session:tenant"].ciphertext, secret) {
		t.Fatal("plaintext in ciphertext")
	}
	got, err := s.Get("session:tenant")
	if err != nil || !bytes.Equal(got, secret) {
		t.Fatal("get", err)
	}
	clear(got)
	restart, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer restart.Close()
	if _, err = restart.Get("session:tenant"); err == nil {
		t.Fatal("credential survived restart")
	}
	s.Delete("session:tenant")
	if _, err = s.Get("session:tenant"); err == nil {
		t.Fatal("credential survived delete")
	}
	if err = s.Put("short", secret, time.Now().Add(20*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	if _, err = s.Get("short"); err == nil {
		t.Fatal("expired credential available")
	}
}
func TestCredentialAEADRejectsTamperingAndWrongScope(t *testing.T) {
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Put("a", []byte("synthetic"), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	s.entries["b"] = s.entries["a"]
	if _, err = s.Get("b"); err == nil {
		t.Fatal("wrong AAD accepted")
	}
	delete(s.entries, "b")
	s.entries["a"].ciphertext[len(s.entries["a"].ciphertext)-1] ^= 1
	if _, err = s.Get("a"); err == nil {
		t.Fatal("tampering accepted")
	}
}
