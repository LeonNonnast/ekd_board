// Package stored encrypts consented credentials. It never logs key material.
package stored

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"

	"github.com/google/uuid"
)

var ErrUnavailable = errors.New("stored credential unavailable")

type Cipher struct {
	aead    cipher.AEAD
	version int
}
type Envelope struct {
	Ciphertext, Nonce []byte
	KeyVersion        int
}

func (*Cipher) String() string    { return "credentials.stored{redacted}" }
func (*Cipher) GoString() string  { return "credentials.stored{redacted}" }
func (Envelope) String() string   { return "credential.envelope{redacted}" }
func (Envelope) GoString() string { return "credential.envelope{redacted}" }
func New(key []byte, version int) (*Cipher, error) {
	if len(key) != 32 || version < 1 || int64(version) > 2147483647 {
		return nil, ErrUnavailable
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrUnavailable
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrUnavailable
	}
	return &Cipher{aead: aead, version: version}, nil
}
func aad(account uuid.UUID, version int) []byte {
	b := make([]byte, 20)
	copy(b, account[:])
	binary.BigEndian.PutUint32(b[16:], uint32(version))
	return b
}
func (c *Cipher) Seal(account uuid.UUID, key []byte) (Envelope, error) {
	if account == uuid.Nil || len(key) == 0 {
		return Envelope{}, ErrUnavailable
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return Envelope{}, ErrUnavailable
	}
	return Envelope{c.aead.Seal(nil, nonce, key, aad(account, c.version)), nonce, c.version}, nil
}
func (c *Cipher) Open(account uuid.UUID, e Envelope) ([]byte, error) {
	if account == uuid.Nil || e.KeyVersion != c.version || len(e.Nonce) != c.aead.NonceSize() {
		return nil, ErrUnavailable
	}
	key, err := c.aead.Open(nil, e.Nonce, e.Ciphertext, aad(account, e.KeyVersion))
	if err != nil {
		return nil, ErrUnavailable
	}
	return key, nil
}

// CheckVersion serializes grants with rotation and prevents an old server from
// writing envelopes after the database has moved to the next master version.
func (c *Cipher) CheckVersion(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO credential_key_version(singleton,version) VALUES(true,$1) ON CONFLICT DO NOTHING`, c.version); err != nil {
		return ErrUnavailable
	}
	var version int
	if err := tx.QueryRowContext(ctx, `SELECT version FROM credential_key_version WHERE singleton FOR UPDATE`).Scan(&version); err != nil || version != c.version {
		return ErrUnavailable
	}
	return nil
}
func (c *Cipher) Put(ctx context.Context, tx *sql.Tx, account uuid.UUID, key []byte) error {
	if err := c.CheckVersion(ctx, tx); err != nil {
		return err
	}
	e, err := c.Seal(account, key)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO stored_credential(account_id,ciphertext,nonce,key_version) VALUES($1,$2,$3,$4) ON CONFLICT(account_id) DO UPDATE SET ciphertext=excluded.ciphertext,nonce=excluded.nonce,key_version=excluded.key_version,created_at=now()`, account, e.Ciphertext, e.Nonce, e.KeyVersion)
	if err != nil {
		return ErrUnavailable
	}
	return nil
}

// Rotate is atomic. Stop server/workers first, rotate, then restart with the new
// environment. No plaintext or provider request leaves this process.
func Rotate(ctx context.Context, db *sql.DB, old, next *Cipher) error {
	if next.version <= old.version {
		return ErrUnavailable
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return ErrUnavailable
	}
	defer func() { _ = tx.Rollback() }()
	if err = old.CheckVersion(ctx, tx); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT account_id,ciphertext,nonce,key_version FROM stored_credential ORDER BY account_id FOR UPDATE`)
	if err != nil {
		return ErrUnavailable
	}
	type row struct {
		id uuid.UUID
		e  Envelope
	}
	var values []row
	for rows.Next() {
		var r row
		if err = rows.Scan(&r.id, &r.e.Ciphertext, &r.e.Nonce, &r.e.KeyVersion); err != nil {
			break
		}
		values = append(values, r)
	}
	scanErr := rows.Err()
	_ = rows.Close()
	if err != nil || scanErr != nil {
		return ErrUnavailable
	}
	for _, r := range values {
		key, e := old.Open(r.id, r.e)
		if e != nil {
			return e
		}
		envelope, e := next.Seal(r.id, key)
		clear(key)
		if e != nil {
			return e
		}
		if _, err = tx.ExecContext(ctx, `UPDATE stored_credential SET ciphertext=$2,nonce=$3,key_version=$4 WHERE account_id=$1`, r.id, envelope.Ciphertext, envelope.Nonce, envelope.KeyVersion); err != nil {
			return ErrUnavailable
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE credential_key_version SET version=$1 WHERE singleton`, next.version); err != nil {
		return ErrUnavailable
	}
	if err = tx.Commit(); err != nil {
		return ErrUnavailable
	}
	return nil
}
