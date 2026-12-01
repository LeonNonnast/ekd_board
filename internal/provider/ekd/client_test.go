package ekd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/provider"
)

const installationID = "00000000-0000-4000-8000-000000000001"

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fixture(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../../tests/fixtures/ekd", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func testClient(fn roundTrip) *Client { c := New("synthetic-secret"); c.http.Transport = fn; return c }
func response(status int, b []byte) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(b)))}
}
func query() provider.Query {
	return provider.Query{Kind: provider.Work, Scope: provider.Common, Period: provider.Day, LocalDate: "2015-11-29", Resolution: "60m"}
}
func find(t *testing.T, d provider.Data, ch provider.Channel) provider.Series {
	t.Helper()
	for _, s := range d.Series {
		if s.Channel == ch {
			return s
		}
	}
	t.Fatalf("missing %s", ch)
	return provider.Series{}
}

func TestAllFixtures(t *testing.T) {
	paths, err := filepath.Glob("../../../tests/fixtures/ekd/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 25 {
		t.Fatalf("fixture count: %d", len(paths))
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			name := filepath.Base(path)
			b := fixture(t, name)
			q := query()
			switch {
			case strings.HasPrefix(name, "error_"):
				code, _ := strconv.Atoi(strings.Split(name, "_")[1])
				e := responseError(code, b, "", time.Time{})
				var pe *provider.Error
				if !errors.As(e, &pe) || pe.Status != code {
					t.Fatal(e)
				}
				expected := map[int]provider.ErrorClass{400: provider.BadRequest, 401: provider.Unauthorized, 404: provider.NotFound, 501: provider.NotImplemented}[code]
				if strings.Contains(name, "invalid_api_key") {
					expected = provider.KeyInvalid
				}
				if pe.Class != expected {
					t.Fatal(pe)
				}
			case name == "customer_installation.json":
				c := testClient(func(*http.Request) (*http.Response, error) { return response(200, b), nil })
				out, e := c.ListInstallations(t.Context(), provider.Conditional{})
				if e != nil || len(out.Items) != 1 {
					t.Fatalf("%v", e)
				}
			case name == "customer_apiAccess.json":
				c := testClient(func(*http.Request) (*http.Response, error) { return response(200, b), nil })
				out, e := c.KeyInfo(t.Context(), provider.Conditional{})
				if e != nil || out.ValidUntil == nil {
					t.Fatalf("%v", e)
				}
			case name == "now_all_power.json":
				d, e := parseNow(b)
				if e != nil || !d.Instant {
					t.Fatalf("%v", e)
				}
				if *find(t, d, provider.House).Samples[0].Value != 900 {
					t.Fatal("house sign")
				}
				for _, s := range d.Series {
					if s.Channel == provider.HeatPump || s.Channel == provider.HeatingRod {
						t.Fatal("invented device")
					}
				}
			case strings.HasPrefix(name, "total_"):
				if strings.Contains(name, "week") {
					q.Period = provider.Week
				}
				d, e := parseTotals(b, q)
				if e != nil || len(d.Series) != 6 {
					t.Fatalf("%v", e)
				}
			default:
				if strings.Contains(name, "power") {
					q.Kind = provider.Power
				}
				if strings.Contains(name, "consumption") {
					q.Scope = provider.Consumption
				}
				if strings.Contains(name, "stateOfCharge") {
					q.Scope = provider.SOC
				}
				for _, p := range []provider.Period{provider.Week, provider.Month, provider.Year} {
					if strings.Contains(name, string(p)) {
						q.Period = p
					}
				}
				if strings.Contains(name, "summer") {
					q.LocalDate = "2015-07-15"
				}
				if strings.Contains(name, "today") {
					q.LocalDate = "2015-11-30"
				}
				if strings.Contains(name, "gridDraw") {
					b = []byte(`{"gridDraw":` + string(b) + `}`)
				}
				d, e := ParseHistory(b, q)
				if e != nil || len(d.Series) == 0 {
					t.Fatalf("%v", e)
				}
				for _, s := range d.Series {
					for _, sample := range s.Samples {
						if !sample.From.Before(sample.To) || sample.From.Location() != time.UTC {
							t.Fatal("interval")
						}
					}
				}
				if strings.Contains(name, "nodata") {
					for _, s := range d.Series {
						if s.Quality != provider.UnavailableQuality {
							t.Fatal("all-null total zero treated as data")
						}
					}
				}
				if strings.Contains(name, "consumption") {
					if fmt.Sprint(d.AvailableChannels) != "[house wallbox]" {
						t.Fatalf("devices %v", d.AvailableChannels)
					}
				}
			}
		})
	}
}
func TestNowNullAndSignChanges(t *testing.T) {
	for _, value := range []float64{-300, 0, 300} {
		b := fmt.Appendf(nil, `{"gridPower":%g,"batteryPower":%g,"housePower":-100,"pvPower":null}`, value, value)
		d, err := parseNow(b)
		if err != nil {
			t.Fatal(err)
		}
		imp, exp := *find(t, d, provider.GridImport).Samples[0].Value, *find(t, d, provider.GridExport).Samples[0].Value
		if imp-exp != value || imp < 0 || exp < 0 {
			t.Fatal("grid directions")
		}
		battery := find(t, d, provider.BatteryDischarge).Samples[0]
		if !battery.Derived || !BatteryPositiveDischarges {
			t.Fatal("unconfirmed battery interpretation not marked")
		}
		if find(t, d, provider.PV).Samples[0].Value != nil {
			t.Fatal("null became zero")
		}
	}
	if _, err := parseNow([]byte(`{"pvPower":"secret"}`)); err == nil {
		t.Fatal("bad type")
	}
}
func TestHistoryValidation(t *testing.T) {
	q := query()
	for _, raw := range []string{`null`, `[]`, `{"generation":{"timeline":"bad"}}`, `{"generation":{"total":0}}`} {
		if _, err := ParseHistory([]byte(raw), q); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	for _, raw := range []string{
		`{"generation":{"timeline":[{"fromTimestamp":null,"toTimestamp":null,"value":0}]}}`,
		`{"generation":{"timeline":[{"fromTimestamp":"2015-11-29T01:00:00Z","toTimestamp":"2015-11-29T00:00:00Z","value":0}]}}`,
		`{"generation":{"timeline":[{"fromTimestamp":"2015-11-29T00:00:00Z","toTimestamp":"2015-11-29T01:00:00Z","value":-1}]}}`,
	} {
		d, err := ParseHistory([]byte(raw), q)
		if err != nil || find(t, d, provider.PV).Quality != provider.Invalid {
			t.Fatalf("invalid data accepted %v", err)
		}
	}
	q.Scope = provider.Consumption
	d, err := ParseHistory([]byte(`{"house":{"total":null,"timeline":[]},"wallbox":null}`), q)
	if err != nil || fmt.Sprint(d.AvailableChannels) != "[house]" || find(t, d, provider.House).Quality != provider.UnavailableQuality {
		t.Fatal("empty object capability")
	}
}
func TestBalanceNeverCorrects(t *testing.T) {
	b := fixture(t, "total_common_work_day.json")
	var obj map[string]float64
	if err := json.Unmarshal(b, &obj); err != nil {
		t.Fatal(err)
	}
	obj["generation"] = 999999
	b, err := json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	d, err := parseTotals(b, query())
	if err != nil {
		t.Fatal(err)
	}
	s := find(t, d, provider.PV)
	if s.Quality != provider.Invalid || *s.Samples[0].Value != 999999 {
		t.Fatal("balance corrected or ignored")
	}
}
func TestTransportContractAndConditional(t *testing.T) {
	c := testClient(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "product.ekd-iot.de" || r.Header.Get("x-client-api-key") != "synthetic-secret" || r.Header.Get("x-client-type") != "de.ekd.customer.apiclient" || r.Header.Get("If-None-Match") != "old" {
			t.Fatal("transport contract")
		}
		if r.URL.Query().Get("date") != "2015-11-29" {
			t.Fatal("local date")
		}
		if strings.Contains(r.URL.Path, "consumption") {
			if r.URL.Query().Has("resolution") {
				t.Fatal("ignored resolution sent")
			}
		} else if strings.Contains(r.URL.Path, "history") && r.URL.Query().Get("resolution") != "60m" {
			t.Fatal("implicit resolution")
		}
		resp := response(304, nil)
		resp.Header.Set("ETag", "new")
		return resp, nil
	})
	q := query()
	for _, scope := range []provider.Scope{provider.Common, provider.Consumption, provider.SOC} {
		q.Scope = scope
		d, err := c.History(t.Context(), installationID, q, provider.Conditional{ETag: "old"})
		if err != nil || !d.NotModified || len(d.Series) != 0 || d.ETag != "new" {
			t.Fatal("304 contract")
		}
	}
	if !New("synthetic").http.Transport.(*http.Transport).DisableKeepAlives {
		t.Fatal("transport may retry a reused connection")
	}
	if c.http.Timeout != 15*time.Second {
		t.Fatal("timeout")
	}
	if c.http.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("redirect enabled")
	}
	count := 0
	c.http.Transport = roundTrip(func(*http.Request) (*http.Response, error) { count++; return response(500, nil), nil })
	_, _ = c.Now(t.Context(), installationID, provider.Conditional{})
	if count != 1 {
		t.Fatal("automatic retry")
	}
	_, err := c.Now(t.Context(), "../../bad", provider.Conditional{})
	if err == nil || count != 1 {
		t.Fatal("path injection")
	}
	q.Resolution = ""
	_, err = c.History(t.Context(), installationID, q, provider.Conditional{})
	if err == nil || count != 1 {
		t.Fatal("implicit default")
	}
}
func TestErrorsRedactAndClassify(t *testing.T) {
	for _, tc := range []struct {
		status int
		class  provider.ErrorClass
	}{{400, provider.BadRequest}, {401, provider.Unauthorized}, {403, provider.Forbidden}, {404, provider.NotFound}, {429, provider.RateLimited}, {500, provider.Unavailable}, {503, provider.Unavailable}, {501, provider.NotImplemented}, {302, provider.Unavailable}} {
		c := testClient(func(*http.Request) (*http.Response, error) {
			resp := response(tc.status, []byte(`{"error":{"message":"synthetic-secret"}}`))
			resp.Header.Set("Retry-After", "60")
			return resp, nil
		})
		_, err := c.Now(t.Context(), installationID, provider.Conditional{})
		var pe *provider.Error
		if !errors.As(err, &pe) || pe.Class != tc.class {
			t.Fatalf("%d: %v", tc.status, err)
		}
		if strings.Contains(fmt.Sprintf("%v %+v %#v %v %#v %#v", err, err, err, c, c, *c), "synthetic-secret") {
			t.Fatal("credential leak")
		}
		if tc.status == 429 && pe.RetryAt.IsZero() {
			t.Fatal("retry-after")
		}
	}
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded, errors.New("synthetic-secret")} {
		c := testClient(func(*http.Request) (*http.Response, error) { return nil, cause })
		_, err := c.Now(t.Context(), installationID, provider.Conditional{})
		if strings.Contains(fmt.Sprintf("%+v", err), "synthetic-secret") {
			t.Fatal("wrapped transport leak")
		}
		if cause == context.Canceled && !errors.Is(err, context.Canceled) {
			t.Fatal("cancellation lost")
		}
	}
	c := testClient(func(*http.Request) (*http.Response, error) {
		return response(200, []byte(`{"pvPower":"synthetic-secret"}`)), nil
	})
	_, err := c.Now(t.Context(), installationID, provider.Conditional{})
	if err == nil || strings.Contains(err.Error(), "synthetic-secret") {
		t.Fatal("parser leak")
	}
}
func FuzzParseHistory(f *testing.F) {
	paths, _ := filepath.Glob("../../../tests/fixtures/ekd/history*.json")
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		var decoded any
		if err := json.Unmarshal(b, &decoded); err != nil {
			f.Fatal(err)
		}
		var shrink func(any)
		shrink = func(v any) {
			switch node := v.(type) {
			case map[string]any:
				if timeline, ok := node["timeline"].([]any); ok && len(timeline) > 2 {
					node["timeline"] = timeline[:2]
				}
				for _, child := range node {
					shrink(child)
				}
			case []any:
				for _, child := range node {
					shrink(child)
				}
			}
		}
		shrink(decoded)
		b, err = json.Marshal(decoded)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b, uint8(0))
	}
	f.Add([]byte(`null`), uint8(1))
	f.Fuzz(func(t *testing.T, b []byte, scope uint8) {
		q := query()
		q.Scope = []provider.Scope{provider.Common, provider.Consumption, provider.SOC}[scope%3]
		d, err := ParseHistory(b, q)
		if err != nil {
			return
		}
		for _, s := range d.Series {
			for _, sample := range s.Samples {
				if sample.Value == nil && sample.Quality == provider.Complete {
					t.Fatal("null marked complete")
				}
			}
		}
	})
}

func TestEmptyInstallationScopeIsValidResponse(t *testing.T) {
	c := New("synthetic")
	c.http.Transport = roundTrip(func(*http.Request) (*http.Response, error) { return response(200, []byte(`[]`)), nil })
	out, err := c.ListInstallations(t.Context(), provider.Conditional{})
	if err != nil || len(out.Items) != 0 {
		t.Fatal("empty scope must reach auth as no_installation", err)
	}
}

func TestObserverCountsActualAttemptsWithFixedEndpointClasses(t *testing.T) {
	for _, status := range []int{200, 304, 401, 429, 503, 0} {
		c := testClient(func(*http.Request) (*http.Response, error) {
			if status == 0 {
				return nil, context.DeadlineExceeded
			}
			return response(status, []byte(`[]`)), nil
		})
		calls := 0
		c.Observe(func(endpoint string, got int) {
			calls++
			if endpoint != "installations" || got != status {
				t.Fatalf("observer: %q %d", endpoint, got)
			}
		})
		_, _ = c.ListInstallations(t.Context(), provider.Conditional{})
		if calls != 1 {
			t.Fatal("attempt count", calls)
		}
	}
}
