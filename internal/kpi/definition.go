// Package kpi compiles and evaluates deterministic, versioned KPI definitions.
// It performs no network, filesystem, database or provider access.
package kpi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	kpicontract "github.com/LeonNonnast/ekd_board/contracts/kpi"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

const DSLVersion = "cel-kpi/v1"
const KernelVersion = "3"
const MaxDefinitionBytes = 64 << 10
const MaxImportBytes = 8 << 20
const MaxDefinitions = 256

type Input struct {
	Channel     string       `json:"channel"`
	Kind        string       `json:"kind"`
	Unit        string       `json:"unit"`
	Integration *Integration `json:"integration,omitempty"`
}
type Integration struct {
	Method        string `json:"method"`
	MaxGapSeconds int    `json:"maxGapSeconds"`
}
type Dependency struct {
	Alias   string `json:"alias"`
	ID      string `json:"id"`
	Version int    `json:"version"`
	Hash    string `json:"hash"`
}
type ResultType struct {
	Unit  string `json:"unit"`
	Shape string `json:"shape"`
}
type Quality struct {
	MinCoverage float64 `json:"minCoverage"`
}
type Assumption struct {
	Code             string `json:"code"`
	RequiresEvidence bool   `json:"requiresEvidence"`
}
type Thresholds struct {
	BatteryFullPercent  float64 `json:"batteryFullPercent"`
	BatteryEmptyPercent float64 `json:"batteryEmptyPercent"`
	NightStart          string  `json:"nightStart"`
	NightEnd            string  `json:"nightEnd"`
}
type Tariff struct {
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	CentsPerKWh string    `json:"centsPerKWh"`
}

type EvalContext struct {
	Tariffs  map[string][]Tariff `json:"tariffs,omitempty"`
	Start    time.Time           `json:"start"`
	End      time.Time           `json:"end"`
	Timezone string              `json:"timezone"`
	DataAsOf time.Time           `json:"dataAsOf"`
	// Overrides and evidence are supplied by the authorized caller, never by a formula.
	Thresholds           *Thresholds     `json:"-"`
	ConfigurationVersion string          `json:"-"`
	Evidence             map[string]bool `json:"-"`
}
type Interval struct {
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Value  *float64  `json:"value"`
	Status string    `json:"status"`
}
type Bundle map[string][]Interval

type testVector struct {
	Name      string      `json:"name"`
	Context   EvalContext `json:"context"`
	Inputs    Bundle      `json:"inputs"`
	Confirmed []string    `json:"confirmedAssumptions"`
	Expected  struct {
		Value     any     `json:"value"`
		Coverage  float64 `json:"coverage"`
		Status    string  `json:"status"`
		Tolerance float64 `json:"absoluteTolerance"`
	} `json:"expected"`
}
type definition struct {
	Role    string            `json:"role,omitempty"`
	Name    map[string]string `json:"name"`
	Explain struct {
		Was          map[string]string `json:"was"`
		Wie          map[string]string `json:"wie"`
		Completeness map[string]string `json:"vollstaendigkeit"`
	} `json:"explain"`
	SchemaVersion int              `json:"schemaVersion"`
	DSL           string           `json:"dsl"`
	ID            string           `json:"id"`
	Version       int              `json:"version"`
	Status        string           `json:"status"`
	Inputs        map[string]Input `json:"inputs"`
	Dependencies  []Dependency     `json:"dependencies"`
	Formula       string           `json:"formula"`
	Result        ResultType       `json:"result"`
	Quality       Quality          `json:"quality"`
	Assumptions   []Assumption     `json:"assumptions"`
	Thresholds    Thresholds       `json:"thresholds"`
	TestVectors   []testVector     `json:"testVectors"`
	hash          string
	yaml          []byte
}

func (d *definition) key() string { return fmt.Sprintf("%s@%d", d.ID, d.Version) }

// Diagnostic contains public definition information, never measurement values.
type Diagnostic struct {
	Code, Definition, Field string
	Line, Column            int
	Detail                  string
}

func (e *Diagnostic) Error() string {
	return fmt.Sprintf("%s: %s %s (%d:%d): %s", e.Code, e.Definition, e.Field, e.Line, e.Column, e.Detail)
}
func problem(code, key, field, detail string) error {
	return &Diagnostic{Code: code, Definition: key, Field: field, Detail: detail}
}

// Loader owns an immutable compiled schema and can be shared across goroutines.
type Loader struct{ schema *jsonschema.Schema }
type noLoader struct{}

func (noLoader) Load(string) (any, error) { return nil, errors.New("external schemas are forbidden") }
func NewLoader() (*Loader, error) {
	c := jsonschema.NewCompiler()
	c.UseLoader(noLoader{})
	c.AssertFormat()
	var schema any
	if err := json.Unmarshal([]byte(kpicontract.Schema()), &schema); err != nil {
		return nil, err
	}
	if err := c.AddResource("urn:ekd-board:kpi:definition:1", schema); err != nil {
		return nil, err
	}
	s, err := c.Compile("urn:ekd-board:kpi:definition:1")
	if err != nil {
		return nil, fmt.Errorf("definition schema: %w", err)
	}
	return &Loader{s}, nil
}
func (l *Loader) load(ctx context.Context, data []byte) (*definition, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(data) > MaxDefinitionBytes || !utf8.Valid(data) {
		return nil, problem("resource_limit", "", "yaml", "expected UTF-8, at most 64 KiB")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var root yaml.Node
	if err := dec.Decode(&root); err != nil {
		return nil, problem("schema", "", "yaml", "invalid YAML")
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, problem("schema", "", "yaml", "exactly one document required")
	}
	var visit func(*yaml.Node, int) error
	visit = func(n *yaml.Node, depth int) error {
		if depth > 32 {
			return problem("resource_limit", "", "yaml", "nesting exceeds 32")
		}
		if n.Kind == yaml.AliasNode || n.Anchor != "" || n.Style&yaml.TaggedStyle != 0 || n.Tag == "!!merge" {
			return problem("schema", "", "yaml", "aliases, anchors, tags and merge keys forbidden")
		}
		keys := map[string]bool{}
		for i, child := range n.Content {
			if n.Kind == yaml.MappingNode && i%2 == 0 {
				if child.Kind != yaml.ScalarNode || child.Tag != "!!str" || keys[child.Value] {
					return problem("schema", "", "yaml", "duplicate or non-string key")
				}
				keys[child.Value] = true
			}
			if err := visit(child, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(&root, 0); err != nil {
		return nil, err
	}
	var obj any
	if err := root.Decode(&obj); err != nil {
		return nil, problem("schema", "", "yaml", "invalid values")
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return nil, problem("schema", "", "yaml", "expected finite JSON values")
	}
	if err = json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	if err = l.schema.Validate(obj); err != nil {
		return nil, problem("schema", "", "yaml", err.Error())
	}
	var d definition
	if err = json.Unmarshal(raw, &d); err != nil {
		return nil, problem("schema", "", "yaml", "invalid timestamps or values")
	}
	hash := sha256.Sum256(data)
	d.hash = hex.EncodeToString(hash[:])
	d.yaml = bytes.Clone(data)
	if err = checkThresholds(d.Thresholds); err != nil {
		return nil, problem("threshold", d.key(), "thresholds", err.Error())
	}
	codes := map[string]bool{}
	for _, a := range d.Assumptions {
		if codes[a.Code] {
			return nil, problem("schema", d.key(), "assumptions", "duplicate code")
		}
		codes[a.Code] = true
	}
	for _, v := range d.TestVectors {
		if err = checkContext(v.Context); err != nil {
			return nil, problem("context", d.key(), "testVectors", err.Error())
		}
		for _, code := range v.Confirmed {
			if !codes[code] {
				return nil, problem("unknown_reference", d.key(), "testVectors", "undeclared assumption")
			}
		}
	}
	// Public explanation text is plain text; reject unsupported markup and forbidden promises.
	for _, field := range []string{"name", "description", "explain", "assumptions"} {
		if err = checkText(obj.(map[string]any)[field]); err != nil {
			return nil, problem("public_text", d.key(), field, err.Error())
		}
	}
	return &d, ctx.Err()
}
func checkText(v any) error {
	switch x := v.(type) {
	case []any:
		for _, v := range x {
			if m, ok := v.(map[string]any); ok {
				if err := checkText(m["description"]); err != nil {
					return err
				}
			}
		}
	case map[string]any:
		for _, v := range x {
			if err := checkText(v); err != nil {
				return err
			}
		}
	case string:
		lower := strings.ToLower(x)
		words := strings.FieldsFunc(lower, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' })
		for _, word := range words {
			for _, forbidden := range []string{"coverage", "kpi", "scope", "sync", "tenant", "mandant", "session", "token", "api", "endpunkt", "payload", "soc", "kwp", "autarkie", "autarkiegrad", "eigenverbrauchsquote", "definitionsversion", "hash", "watermark", "backfill", "null", "nan", "undefined"} {
				if word == forbidden {
					return errors.New("technical term in public explanation")
				}
			}
		}
		for _, word := range []string{"<", ">", "kostenlos", "werbefrei", "gratis", "free of charge", "ad-free", "beta", "in entwicklung", "anmeldung folgt", "kein tracking", "no tracking"} {
			if strings.Contains(lower, word) {
				return errors.New("unsupported markup or public wording")
			}
		}
	}
	return nil
}
func checkThresholds(t Thresholds) error {
	if !finite(t.BatteryEmptyPercent) || !finite(t.BatteryFullPercent) || t.BatteryEmptyPercent < 0 || t.BatteryFullPercent > 100 || t.BatteryEmptyPercent >= t.BatteryFullPercent {
		return errors.New("empty must be below full within 0..100")
	}
	a, e1 := time.Parse("15:04", t.NightStart)
	b, e2 := time.Parse("15:04", t.NightEnd)
	if e1 != nil || e2 != nil || a.Equal(b) {
		return errors.New("distinct HH:MM night boundaries required")
	}
	return nil
}
func checkContext(c EvalContext) error {
	if c.Start.IsZero() || !c.Start.Before(c.End) || c.DataAsOf.IsZero() || c.Start.Year() < 1 || c.End.Year() > 9999 || c.DataAsOf.Year() < 1 || c.DataAsOf.Year() > 9999 {
		return errors.New("explicit start < end and dataAsOf required")
	}
	if c.Timezone == "" || c.Timezone == "Local" {
		return errors.New("explicit IANA timezone required")
	}
	if _, err := time.LoadLocation(c.Timezone); err != nil {
		return errors.New("unknown IANA timezone")
	}
	if c.Thresholds != nil {
		if c.ConfigurationVersion == "" {
			return errors.New("threshold override requires configuration version")
		}
		return checkThresholds(*c.Thresholds)
	}
	return nil
}

// Metadata is public definition metadata used by storage adapters to resolve pins.
type Metadata struct {
	Info
	Dependencies     []Dependency
	RequiresEvidence bool
}

func (l *Loader) Inspect(ctx context.Context, source []byte) (Metadata, error) {
	d, err := l.load(ctx, source)
	if err != nil {
		return Metadata{}, err
	}
	m := Metadata{Info: Info{d.ID, d.Version, d.hash, d.Status}, Dependencies: append([]Dependency(nil), d.Dependencies...)}
	for _, a := range d.Assumptions {
		m.RequiresEvidence = m.RequiresEvidence || a.RequiresEvidence
	}
	return m, nil
}
