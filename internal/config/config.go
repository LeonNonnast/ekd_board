package config

import (
	"encoding/base64"
	"errors"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

type Config struct {
	MetricsToken, Provider                                                            string
	CredentialMasterKeyVersion                                                        int
	TrustedProxyCIDRs                                                                 []netip.Prefix
	Environment, Port, DatabaseURL, SessionSecret, CredentialMasterKey, PublicBaseURL string
}

// Load never includes configuration values in errors: these may contain secrets.
func Load(get func(string) string) (Config, error) {
	c := Config{Environment: get("APP_ENV"), Port: get("PORT"), DatabaseURL: get("DATABASE_URL"), SessionSecret: get("SESSION_SECRET"), CredentialMasterKey: get("CREDENTIAL_MASTER_KEY"), PublicBaseURL: get("PUBLIC_BASE_URL")}
	c.MetricsToken = get("METRICS_TOKEN")
	c.Provider = get("PROVIDER")
	if c.Provider == "" {
		c.Provider = "ekd"
	}
	if c.Provider != "ekd" && c.Provider != "sim" {
		return c, errors.New("PROVIDER must be ekd or sim")
	}
	if c.Environment == "production" && c.Provider != "ekd" {
		return c, errors.New("production requires PROVIDER=ekd")
	}
	c.CredentialMasterKeyVersion = 1
	if raw := get("CREDENTIAL_MASTER_KEY_VERSION"); raw != "" {
		n, e := strconv.Atoi(raw)
		if e != nil || n < 1 || int64(n) > 2147483647 {
			return c, errors.New("CREDENTIAL_MASTER_KEY_VERSION requires a positive 32-bit integer")
		}
		c.CredentialMasterKeyVersion = n
	}
	if raw := get("TRUSTED_PROXY_CIDRS"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			prefix, e := netip.ParsePrefix(strings.TrimSpace(part))
			if e != nil || prefix.Bits() == 0 {
				return c, errors.New("TRUSTED_PROXY_CIDRS requires explicit non-global networks")
			}
			c.TrustedProxyCIDRs = append(c.TrustedProxyCIDRs, prefix)
		}
	}
	if c.Environment == "" {
		c.Environment = "development"
	}
	if c.Environment != "development" && c.Environment != "test" && c.Environment != "staging" && c.Environment != "production" {
		return c, errors.New("APP_ENV must be development, test, staging or production")
	}
	if c.Port == "" {
		c.Port = "8080"
	}
	p, err := strconv.Atoi(c.Port)
	if err != nil || p < 1 || p > 65535 {
		return c, errors.New("PORT must be 1..65535")
	}
	if (c.Environment == "production" || c.Environment == "staging") && (c.DatabaseURL == "" || c.SessionSecret == "" || c.CredentialMasterKey == "" || c.PublicBaseURL == "" || c.MetricsToken == "") {
		return c, errors.New("production/staging requires DATABASE_URL, SESSION_SECRET, CREDENTIAL_MASTER_KEY, PUBLIC_BASE_URL and METRICS_TOKEN")
	}
	if c.DatabaseURL != "" {
		u, e := url.Parse(c.DatabaseURL)
		if e != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
			return c, errors.New("DATABASE_URL must be a PostgreSQL URL")
		}
		if (c.Environment == "production" || c.Environment == "staging") && u.Query().Get("sslmode") != "require" && u.Query().Get("sslmode") != "verify-full" {
			return c, errors.New("production DATABASE_URL requires TLS")
		}
	}
	for _, s := range []string{c.SessionSecret, c.CredentialMasterKey, c.MetricsToken} {
		if s != "" {
			b, e := base64.StdEncoding.DecodeString(s)
			if e != nil || len(b) != 32 {
				return c, errors.New("secrets must be base64-encoded 32-byte keys")
			}
		}
	}
	if c.PublicBaseURL == "" {
		c.PublicBaseURL = "http://localhost:" + c.Port
	}
	u, err := url.Parse(c.PublicBaseURL)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "http" && u.Scheme != "https") || ((c.Environment == "production" || c.Environment == "staging") && u.Scheme != "https") {
		return c, errors.New("PUBLIC_BASE_URL must be an origin (HTTPS in production)")
	}
	return c, nil
}
