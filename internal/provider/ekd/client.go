// Package ekd implements the documented EKD API and the recorded deviations.
package ekd

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

const baseURL = "https://product.ekd-iot.de/api/v1"
const maxBody = 8 << 20

// BatteryPositiveDischarges is [Abgeleitet], not live-confirmed in motion.
// Open evidence blocker: contracts/providers/ekd/contract.md sections 3 and 4.
const BatteryPositiveDischarges = true

type Client struct {
	key     string
	http    *http.Client
	now     func() time.Time
	observe func(string, int)
}

func (Client) String() string   { return "ekd.Client{redacted}" }
func (Client) GoString() string { return "ekd.Client{redacted}" }

// New fixes the origin and disables redirects, including same-host redirects:
// each call performs at most one request, so external budget accounting is exact.
func New(key string) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// net/http may retry idempotent requests on a reused connection. Fresh
	// connections keep one call equal to one budgeted HTTP request.
	transport.DisableKeepAlives = true
	transport.ResponseHeaderTimeout = 15 * time.Second
	return &Client{key: key, http: &http.Client{Transport: transport, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, now: time.Now}
}

// Observe installs a process-owned observer before the client is used.
func (c *Client) Observe(fn func(string, int)) *Client { c.observe = fn; return c }

var _ provider.Provider = (*Client)(nil)

func (c *Client) get(ctx context.Context, path string, query url.Values, cond provider.Conditional) ([]byte, provider.Meta, error) {
	status := 0
	defer func() {
		if c.observe != nil {
			endpoint := "totals"
			switch {
			case path == "/customer/installation":
				endpoint = "installations"
			case path == "/customer/apiAccess":
				endpoint = "key"
			case strings.Contains(path, "/now/"):
				endpoint = "now"
			case strings.Contains(path, "/history/"):
				endpoint = "history"
			}
			c.observe(endpoint, status)
		}
	}()
	meta := provider.Meta{FetchedAt: c.now().UTC()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+path+"?"+query.Encode(), nil)
	if err != nil {
		return nil, meta, &provider.Error{Class: provider.BadRequest}
	}
	req.Header.Set("x-client-api-key", c.key)
	req.Header.Set("x-client-type", "de.ekd.customer.apiclient")
	if cond.ETag != "" {
		req.Header.Set("If-None-Match", cond.ETag)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, meta, &provider.Error{Class: provider.Unavailable, Canceled: errors.Is(err, context.Canceled), Deadline: errors.Is(err, context.DeadlineExceeded)}
	}
	status = resp.StatusCode
	defer func() { _ = resp.Body.Close() }()
	meta.ETag = resp.Header.Get("ETag")
	if resp.StatusCode == http.StatusNotModified {
		meta.NotModified = true
		return nil, meta, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(body) > maxBody {
		return nil, meta, &provider.Error{Class: provider.Unavailable}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, meta, responseError(resp.StatusCode, body, resp.Header.Get("Retry-After"), meta.FetchedAt)
	}
	return body, meta, nil
}
func responseError(status int, body []byte, retry string, now time.Time) error {
	class := provider.Unavailable
	switch status {
	case 400:
		class = provider.BadRequest
	case 401:
		class = provider.Unauthorized
		var b struct {
			Error struct {
				Code string `json:"errorCode"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &b) == nil && b.Error.Code == "invalid_api_key" {
			class = provider.KeyInvalid
		}
	case 403:
		class = provider.Forbidden
	case 404:
		class = provider.NotFound
	case 429:
		class = provider.RateLimited
	case 501:
		class = provider.NotImplemented
	}
	e := &provider.Error{Class: class, Status: status}
	if seconds, err := time.ParseDuration(retry + "s"); err == nil && seconds >= 0 {
		e.RetryAt = now.Add(seconds)
	} else if date, err := http.ParseTime(retry); err == nil && date.After(now) {
		e.RetryAt = date.UTC()
	}
	return e
}
func parseError() error { return &provider.Error{Class: provider.Unavailable} }
func validID(id string) bool {
	// Provider UUIDs are path segments; reject all path/query/control injection.
	if len(id) != 36 {
		return false
	}
	for i, ch := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if ch != '-' {
				return false
			}
		} else if !strings.ContainsRune("0123456789abcdefABCDEF", ch) {
			return false
		}
	}
	return true
}
func (c *Client) ListInstallations(ctx context.Context, cond provider.Conditional) (provider.Installations, error) {
	b, m, err := c.get(ctx, "/customer/installation", nil, cond)
	out := provider.Installations{Meta: m}
	if err != nil || m.NotModified {
		return out, err
	}
	var items []struct {
		UUID string `json:"uuid"`
	}
	if json.Unmarshal(b, &items) != nil || items == nil {
		return out, parseError()
	}
	seen := map[string]bool{}
	for _, i := range items {
		if !validID(i.UUID) {
			return provider.Installations{}, parseError()
		}
		if !seen[i.UUID] {
			out.Items = append(out.Items, provider.Installation{ID: i.UUID})
			seen[i.UUID] = true
		}
	}
	return out, nil
}
func (c *Client) KeyInfo(ctx context.Context, cond provider.Conditional) (provider.KeyInformation, error) {
	b, m, err := c.get(ctx, "/customer/apiAccess", nil, cond)
	out := provider.KeyInformation{Meta: m}
	if err != nil || m.NotModified {
		return out, err
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(b, &obj) != nil || obj == nil {
		return out, parseError()
	}
	v, ok := obj["apiKeyValidUntil"]
	if !ok {
		return out, parseError()
	}
	if json.Unmarshal(v, &out.ValidUntil) != nil {
		return out, parseError()
	}
	if out.ValidUntil != nil {
		t := out.ValidUntil.UTC()
		out.ValidUntil = &t
	}
	return out, nil
}
func (c *Client) Now(ctx context.Context, id string, cond provider.Conditional) (provider.Data, error) {
	if !validID(id) {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	b, m, err := c.get(ctx, "/installation/"+id+"/now/all/power", nil, cond)
	if err != nil || m.NotModified {
		return provider.Data{Meta: m}, err
	}
	d, err := parseNow(b)
	d.Meta = m
	return d, err
}
func historyQuery(q provider.Query) url.Values {
	v := url.Values{"period": {string(q.Period)}, "date": {q.LocalDate}}
	if q.Scope != provider.Consumption {
		v.Set("resolution", q.Resolution)
	}
	return v
}
func (c *Client) History(ctx context.Context, id string, q provider.Query, cond provider.Conditional) (provider.Data, error) {
	if !validID(id) {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	if err := provider.Validate(q); err != nil {
		return provider.Data{}, err
	}
	suffix := string(q.Scope) + "/" + string(q.Kind)
	if q.Scope == provider.SOC {
		suffix = "stateOfCharge"
	}
	b, m, err := c.get(ctx, "/installation/"+id+"/history/"+suffix, historyQuery(q), cond)
	if err != nil || m.NotModified {
		return provider.Data{Meta: m}, err
	}
	d, err := ParseHistory(b, q)
	d.Meta = m
	return d, err
}
func (c *Client) Totals(ctx context.Context, id string, q provider.Query, cond provider.Conditional) (provider.Data, error) {
	if !validID(id) || q.Scope != provider.Common || q.Kind != provider.Work {
		return provider.Data{}, &provider.Error{Class: provider.BadRequest}
	}
	if _, _, err := provider.Bounds(q); err != nil {
		return provider.Data{}, err
	}
	v := url.Values{"period": {string(q.Period)}, "date": {q.LocalDate}}
	b, m, err := c.get(ctx, "/installation/"+id+"/total/common/work", v, cond)
	if err != nil || m.NotModified {
		return provider.Data{Meta: m}, err
	}
	d, err := parseTotals(b, q)
	d.Meta = m
	return d, err
}
