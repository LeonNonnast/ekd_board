package main

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/config"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/db"
)

func runCredentials(args []string) error {
	if len(args) != 2 || args[0] != "rotate-master" {
		return errors.New("usage: server credentials rotate-master <next-version>; keys via environment only")
	}
	version, err := strconv.Atoi(args[1])
	if err != nil {
		return errors.New("invalid next master version")
	}
	c, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	if c.DatabaseURL == "" || version <= c.CredentialMasterKeyVersion {
		return errors.New("rotation requires database and increasing master version")
	}
	oldKey, err := base64.StdEncoding.DecodeString(c.CredentialMasterKey)
	if err != nil {
		return stored.ErrUnavailable
	}
	defer clear(oldKey)
	nextKey, err := base64.StdEncoding.DecodeString(os.Getenv("CREDENTIAL_NEXT_MASTER_KEY"))
	if err != nil {
		return stored.ErrUnavailable
	}
	defer clear(nextKey)
	old, err := stored.New(oldKey, c.CredentialMasterKeyVersion)
	if err != nil {
		return err
	}
	next, err := stored.New(nextKey, version)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	database, err := db.Open(ctx, c.DatabaseURL)
	if err != nil {
		return errors.New("credential rotation database unavailable")
	}
	defer func() { _ = database.Close() }()
	return stored.Rotate(ctx, database, old, next)
}
