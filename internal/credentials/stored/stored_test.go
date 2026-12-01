package stored

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestCredentialAEADRejectsTamperingAndWrongScope(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	c, err := New(key, 1)
	if err != nil {
		t.Fatal(err)
	}
	account := uuid.New()
	secret := []byte("synthetic-provider-credential")
	envelope, err := c.Seal(account, secret)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := c.Open(account, envelope)
	if err != nil || !bytes.Equal(plain, secret) {
		t.Fatal("roundtrip", err)
	}
	clear(plain)
	other, err := c.Seal(account, secret)
	if err != nil || bytes.Equal(envelope.Nonce, other.Nonce) {
		t.Fatal("nonce reuse", err)
	}
	if _, err = c.Open(uuid.New(), envelope); err == nil {
		t.Fatal("wrong AAD account accepted")
	}
	for _, change := range []string{"ciphertext", "nonce", "version", "short-nonce"} {
		changed := Envelope{append([]byte(nil), envelope.Ciphertext...), append([]byte(nil), envelope.Nonce...), envelope.KeyVersion}
		switch change {
		case "ciphertext":
			changed.Ciphertext[0] ^= 1
		case "nonce":
			changed.Nonce[0] ^= 1
		case "version":
			changed.KeyVersion++
		case "short-nonce":
			changed.Nonce = changed.Nonce[:2]
		}
		if _, err = c.Open(account, changed); err == nil {
			t.Fatal("accepted mutation", change)
		}
	}
	wrong, _ := New(bytes.Repeat([]byte{8}, 32), 1)
	if _, err = wrong.Open(account, envelope); err == nil {
		t.Fatal("wrong master accepted")
	}
	wrongVersion, _ := New(key, 2)
	if _, err = wrongVersion.Open(account, envelope); err == nil {
		t.Fatal("wrong version accepted")
	}
	// Even a relabeled envelope is bound cryptographically to its original version.
	envelope.KeyVersion = 2
	if _, err = wrongVersion.Open(account, envelope); err == nil {
		t.Fatal("version AAD ignored")
	}
	for _, v := range []any{c, envelope} {
		if bytes.Contains([]byte(fmt.Sprintf("%v %#v", v, v)), secret) {
			t.Fatal("format leaked secret")
		}
	}
	for _, n := range []int{0, 16, 24, 33} {
		if _, err = New(make([]byte, n), 1); err == nil {
			t.Fatal("invalid AES-256 key accepted")
		}
	}
	if _, err = New(key, 0); err == nil {
		t.Fatal("version zero accepted")
	}
}
