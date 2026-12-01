package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	secret := base64.StdEncoding.EncodeToString(make([]byte, 32))
	production := map[string]string{"APP_ENV": "production", "METRICS_TOKEN": secret, "DATABASE_URL": "postgres://example/db?sslmode=require", "SESSION_SECRET": secret, "CREDENTIAL_MASTER_KEY": secret, "PUBLIC_BASE_URL": "https://example.com"}
	for _, tc := range []struct {
		name  string
		env   map[string]string
		valid bool
	}{
		{"local", nil, true}, {"production", production, true}, {"missing", map[string]string{"APP_ENV": "production"}, false}, {"port", map[string]string{"PORT": "65536"}, false}, {"environment", map[string]string{"APP_ENV": "prod"}, false}, {"scheme", map[string]string{"DATABASE_URL": "https://example.com"}, false}, {"secret", map[string]string{"SESSION_SECRET": "sensitive-value"}, false}, {"url", map[string]string{"PUBLIC_BASE_URL": "https://example.com/path"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, e := Load(func(k string) string { return tc.env[k] })
			if (e == nil) != tc.valid {
				t.Fatalf("unexpected validation: %v", e)
			}
			if e != nil && strings.Contains(e.Error(), "sensitive-value") {
				t.Fatal("secret leaked")
			}
			if tc.name == "local" && c.Port != "8080" {
				t.Fatal("default port")
			}
		})
	}
	for _, key := range []string{"DATABASE_URL", "SESSION_SECRET", "CREDENTIAL_MASTER_KEY", "PUBLIC_BASE_URL", "METRICS_TOKEN"} {
		t.Run("missing_"+key, func(t *testing.T) {
			env := map[string]string{}
			for k, v := range production {
				env[k] = v
			}
			delete(env, key)
			if _, err := Load(func(k string) string { return env[k] }); err == nil {
				t.Fatal("missing production field accepted")
			}
		})
	}
	for _, patch := range []map[string]string{{"DATABASE_URL": "postgres://example/db?sslmode=disable"}, {"PUBLIC_BASE_URL": "http://example.com"}, {"CREDENTIAL_MASTER_KEY": "invalid"}} {
		env := map[string]string{}
		for k, v := range production {
			env[k] = v
		}
		for k, v := range patch {
			env[k] = v
		}
		if _, err := Load(func(k string) string { return env[k] }); err == nil {
			t.Fatal("unsafe production config accepted")
		}
	}
}

func TestCredentialMasterVersion(t *testing.T) {
	for _, raw := range []string{"0", "-1", "next", "2147483648"} {
		if _, err := Load(func(k string) string {
			if k == "CREDENTIAL_MASTER_KEY_VERSION" {
				return raw
			}
			return ""
		}); err == nil {
			t.Fatal("invalid master version accepted")
		}
	}
	c, err := Load(func(string) string { return "" })
	if err != nil || c.CredentialMasterKeyVersion != 1 {
		t.Fatal("default master version", err)
	}
	c, err = Load(func(k string) string {
		if k == "CREDENTIAL_MASTER_KEY_VERSION" {
			return "2"
		}
		return ""
	})
	if err != nil || c.CredentialMasterKeyVersion != 2 {
		t.Fatal("explicit master version", err)
	}
}

func TestProviderAndMetricsValidation(t *testing.T) {
	for _, patch := range []map[string]string{
		{"APP_ENV": "production", "PROVIDER": "sim"},
		{"PROVIDER": "unknown"}, {"METRICS_TOKEN": "short-private-value"},
		{"APP_ENV": "staging"},
	} {
		if _, err := Load(func(k string) string { return patch[k] }); err == nil {
			t.Fatal("unsafe config accepted")
		}
	}
	c, err := Load(func(k string) string {
		if k == "PROVIDER" {
			return "sim"
		}
		return ""
	})
	if err != nil || c.Provider != "sim" {
		t.Fatal("local simulator", err)
	}
}
