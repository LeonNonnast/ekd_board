package kpi

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/cel-go/cel"
	celenv "github.com/google/cel-go/common/env"
	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

type dimension struct {
	energy, hours, money, percent int
	scale                         float64
	shape                         string
}

func unit(u string) dimension {
	d := dimension{scale: 1, shape: "scalar"}
	switch u {
	case "W":
		d.energy = 1
		d.hours = -1
	case "kW":
		d.energy = 1
		d.hours = -1
		d.scale = 1000
	case "Wh":
		d.energy = 1
	case "kWh":
		d.energy = 1
		d.scale = 1000
	case "%":
		d.percent = 1
	case "h":
		d.hours = 1
	case "ct/kWh":
		d.energy = -1
		d.money = 1
		d.scale = 0.00001
	case "EUR":
		d.money = 1
	}
	return d
}
func seriesUnit(u string) dimension { d := unit(u); d.shape = "series"; return d }
func shaped(u, s string) dimension  { d := unit(u); d.shape = s; return d }
func boolDimension() dimension      { return dimension{shape: "bool"} }
func (d dimension) celType() *cel.Type {
	if d == unit("EUR") {
		return cel.StringType
	}
	switch d.shape {
	case "series":
		return cel.StringType
	case "range":
		return cel.MapType(cel.StringType, cel.DoubleType)
	case "bool":
		return cel.BoolType
	}
	return cel.DoubleType
}

type compiled struct {
	scoped    bool
	def       *definition
	env       *cel.Env
	ast       *cel.Ast
	remaining time.Duration
}

// Catalog is immutable. A caller pins one catalog for the complete evaluation.
type Catalog struct{ definitions map[string]*compiled }
type Info struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Hash    string `json:"hash"`
	Status  string `json:"status"`
}

func (c *Catalog) Definitions() []Info {
	result := make([]Info, 0, len(c.definitions))
	for _, d := range c.definitions {
		result = append(result, Info{d.def.ID, d.def.Version, d.def.hash, d.def.Status})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].ID == result[j].ID {
			return result[i].Version < result[j].Version
		}
		return result[i].ID < result[j].ID
	})
	return result
}
func (c *Catalog) Source(key string) []byte {
	if d := c.definitions[key]; d != nil {
		return append([]byte(nil), d.def.yaml...)
	}
	return nil
}

// Compile validates the complete pinned graph and executes every synthetic test vector.
// A failed vector rejects import and activation, including disabled candidates.
func Compile(ctx context.Context, sources [][]byte) (*Catalog, error) {
	if len(sources) > MaxDefinitions {
		return nil, problem("resource_limit", "", "import", "at most 256 definitions")
	}
	size := 0
	for _, b := range sources {
		size += len(b)
	}
	if size > MaxImportBytes {
		return nil, problem("resource_limit", "", "import", "at most 8 MiB")
	}
	loader, err := NewLoader()
	if err != nil {
		return nil, err
	}
	c := &Catalog{definitions: map[string]*compiled{}}
	for _, source := range sources {
		bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
		started := time.Now()
		d, e := loader.load(bounded, source)
		cancel()
		if e != nil {
			return nil, e
		}
		if old := c.definitions[d.key()]; old != nil {
			return nil, problem("conflict", d.key(), "version", "duplicate definition")
		}
		c.definitions[d.key()] = &compiled{def: d, remaining: 5*time.Second - time.Since(started)}
	}
	state := map[string]int{}
	var visit func(string, int) error
	visit = func(key string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if depth > 16 {
			return problem("resource_limit", key, "dependencies", "DAG depth exceeds 16")
		}
		if state[key] == 1 {
			return problem("cycle", key, "dependencies", "cyclic KPI reference")
		}
		if state[key] == 2 {
			return nil
		}
		item := c.definitions[key]
		if item == nil {
			return problem("unknown_reference", key, "dependencies", "unknown pinned ID/version")
		}
		state[key] = 1
		aliases := map[string]bool{}
		for alias := range item.def.Inputs {
			aliases[alias] = true
		}
		for _, dep := range item.def.Dependencies {
			if aliases[dep.Alias] {
				return problem("conflict", key, "dependencies", "duplicate alias")
			}
			aliases[dep.Alias] = true
			if err := visit(fmt.Sprintf("%s@%d", dep.ID, dep.Version), depth+1); err != nil {
				return err
			}
		}
		state[key] = 2
		return nil
	}
	for _, info := range c.Definitions() {
		if err = visit(fmt.Sprintf("%s@%d", info.ID, info.Version), 1); err != nil {
			return nil, err
		}
	}
	// Check hash pins only after cycle detection so malformed cycles get a useful diagnostic.
	for _, item := range c.definitions {
		for _, dep := range item.def.Dependencies {
			target := c.definitions[fmt.Sprintf("%s@%d", dep.ID, dep.Version)]
			if target.def.hash != dep.Hash {
				return nil, problem("unknown_reference", item.def.key(), "dependencies", "pinned hash does not match")
			}
		}
	}
	for _, info := range c.Definitions() {
		key := fmt.Sprintf("%s@%d", info.ID, info.Version)
		nodes, e := c.closure(key)
		if e != nil {
			return nil, e
		}
		for _, item := range nodes {
			if item.ast != nil {
				continue
			}
			bounded, cancel := context.WithTimeout(ctx, item.remaining)
			started := time.Now()
			e = compileOne(bounded, item, c)
			item.remaining -= time.Since(started)
			cancel()
			if e != nil {
				return nil, e
			}
		}
	}
	for _, info := range c.Definitions() {
		if err = c.testVectors(ctx, fmt.Sprintf("%s@%d", info.ID, info.Version)); err != nil {
			return nil, err
		}
	}
	return c, nil
}
func (c *Catalog) closure(key string) ([]*compiled, error) {
	seen := map[string]bool{}
	var nodes []*compiled
	var walk func(string, int) error
	walk = func(key string, depth int) error {
		if depth > 16 {
			return problem("resource_limit", key, "dependencies", "DAG depth exceeds 16")
		}
		if seen[key] {
			return nil
		}
		seen[key] = true
		if len(seen) > 128 {
			return problem("resource_limit", key, "dependencies", "DAG exceeds 128 nodes")
		}
		n := c.definitions[key]
		if n == nil {
			return problem("unknown_reference", key, "dependencies", "unknown pinned definition")
		}
		for _, dep := range n.def.Dependencies {
			if err := walk(fmt.Sprintf("%s@%d", dep.ID, dep.Version), depth+1); err != nil {
				return err
			}
		}
		nodes = append(nodes, n)
		return nil
	}
	err := walk(key, 1)
	return nodes, err
}

// Manifest resolves all dependencies; disabled definitions cannot be activated.
func (c *Catalog) Manifest(key string) (map[string]Info, error) {
	nodes, err := c.closure(key)
	if err != nil {
		return nil, err
	}
	result := map[string]Info{}
	for _, n := range nodes {
		d := n.def
		if d.Status == "disabled" {
			return nil, problem("disabled", key, "status", "disabled definition in activation graph")
		}
		if old, ok := result[d.ID]; ok && old.Version != d.Version {
			return nil, problem("conflict", key, "dependencies", "two versions of one ID in active manifest")
		}
		result[d.ID] = Info{d.ID, d.Version, d.hash, d.Status}
	}
	return result, nil
}
func declarations() []cel.EnvOption {
	s, n := cel.StringType, cel.DoubleType
	return []cel.EnvOption{
		cel.StdLib(cel.StdLibSubset(&celenv.LibrarySubset{DisableMacros: true, ExcludeFunctions: []*celenv.Function{{Name: "_+_"}, {Name: "_-_"}, {Name: "_*_"}, {Name: "_/_"}}})),
		cel.ClearMacros(), cel.ParserExpressionSizeLimit(4096), cel.ParserRecursionLimit(32),
		cel.Function("_+_", cel.Overload("add_double", []*cel.Type{n, n}, n), cel.Overload("add_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType)),
		cel.Function("_-_", cel.Overload("subtract_double", []*cel.Type{n, n}, n), cel.Overload("subtract_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType)),
		cel.Function("_*_", cel.Overload("multiply_double", []*cel.Type{n, n}, n), cel.Overload("multiply_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType)),
		cel.Function("_/_", cel.Overload("divide_double", []*cel.Type{n, n}, n), cel.Overload("divide_int64", []*cel.Type{cel.IntType, cel.IntType}, cel.IntType)),
		cel.Function("unavailable", cel.Overload("unavailable", []*cel.Type{}, n)),
		cel.Function("averageEnergy", cel.Overload("average_energy", []*cel.Type{s, s}, n)),
		cel.Function("nightEnergy", cel.Overload("night_energy", []*cel.Type{s, s, s}, n)),
		cel.Function("observedWindow", cel.Overload("observed_window", []*cel.Type{s, n, n}, cel.MapType(s, n))),
		cel.Function("activeDuration", cel.Overload("active_duration", []*cel.Type{s, n}, n)),
		cel.Function("coincidentEnergy", cel.Overload("coincident_energy", []*cel.Type{s, s}, n)),
		cel.Function("tariffCost", cel.Overload("tariff_cost", []*cel.Type{s, s}, s)),
		cel.Function("sumEnergy", cel.Overload("sum_energy", []*cel.Type{s}, n)),
		cel.Function("toKWh", cel.Overload("to_kwh", []*cel.Type{n}, n)),
		cel.Function("toWh", cel.Overload("to_wh", []*cel.Type{n}, n)),
		cel.Function("toKW", cel.Overload("to_kw", []*cel.Type{n}, n)),
		cel.Function("ratioPercent", cel.Overload("ratio_percent", []*cel.Type{n, n}, n)),
		cel.Function("extrema", cel.Overload("extrema_percent", []*cel.Type{s}, cel.MapType(s, n))),
		cel.Function("integrate", cel.Overload("integrate_power", []*cel.Type{s, s, cel.IntType}, n)),
		cel.Function("timeMean", cel.Overload("time_mean", []*cel.Type{s}, n)),
		cel.Function("peak", cel.Overload("peak", []*cel.Type{s}, n)),
	}
}
func compileOne(ctx context.Context, item *compiled, c *Catalog) error {
	d := item.def
	options := declarations()
	dims := map[string]dimension{}
	for alias, in := range d.Inputs {
		dims[alias] = seriesUnit(in.Unit)
		options = append(options, cel.Variable(alias, cel.StringType))
	}
	for _, dep := range d.Dependencies {
		targetNode := c.definitions[fmt.Sprintf("%s@%d", dep.ID, dep.Version)]
		if targetNode.scoped {
			return problem("compile", d.key(), "dependencies", "windowed observations cannot be composed in kernel 2")
		}
		target := targetNode.def
		dim := shaped(target.Result.Unit, target.Result.Shape)
		dims[dep.Alias] = dim
		options = append(options, cel.Variable(dep.Alias, dim.celType()))
	}
	env, err := cel.NewCustomEnv(options...)
	if err != nil {
		return problem("compile", d.key(), "formula", err.Error())
	}
	ast, issues := env.Compile(d.Formula)
	if issues.Err() != nil {
		code := "compile"
		message := issues.Err().Error()
		if strings.Contains(message, "undeclared reference") {
			code = "unknown_reference"
		}
		if strings.Contains(message, "recursion depth") || strings.Contains(message, "size limit") {
			code = "resource_limit"
		}
		return problem(code, d.key(), "formula", message)
	}
	// Scoped aggregates own a different requested duration. Until series windows
	// are typed values, prevent combining their coverage with another aggregate.
	checked, err := cel.AstToCheckedExpr(ast)
	if err != nil {
		return err
	}
	scopedRoot := checked.Expr
	if call := scopedRoot.GetCallExpr(); call != nil && call.Function == "toKWh" {
		scopedRoot = call.Args[0]
	}
	count := 0
	var infer func(*exprpb.Expr, int) (dimension, error)
	infer = func(e *exprpb.Expr, depth int) (dimension, error) {
		count++
		if count > 256 || depth > 32 {
			return dimension{}, problem("resource_limit", d.key(), "formula", "AST exceeds 256 nodes or depth 32")
		}
		fail := func(code, msg string) (dimension, error) {
			diag := &Diagnostic{Code: code, Definition: d.key(), Field: "formula", Detail: msg}
			if off, ok := ast.SourceInfo().Positions[e.Id]; ok {
				loc, _ := ast.Source().OffsetLocation(off)
				diag.Line = loc.Line()
				diag.Column = loc.Column() + 1
			}
			return dimension{}, diag
		}
		if id := e.GetIdentExpr(); id != nil {
			dim, ok := dims[id.Name]
			if !ok {
				return fail("unknown_reference", "undeclared alias")
			}
			return dim, nil
		}
		if literal := e.GetConstExpr(); literal != nil {
			switch literal.ConstantKind.(type) {
			case *exprpb.Constant_DoubleValue, *exprpb.Constant_Int64Value:
				return unit("1"), nil
			case *exprpb.Constant_BoolValue:
				return boolDimension(), nil
			case *exprpb.Constant_StringValue:
				return dimension{shape: "string"}, nil
			}
			return fail("compile", "forbidden literal")
		}
		call := e.GetCallExpr()
		if call == nil || call.Target != nil {
			return fail("compile", "forbidden AST node or method")
		}
		args := make([]dimension, len(call.Args))
		for i, a := range call.Args {
			v, err := infer(a, depth+1)
			if err != nil {
				return dimension{}, err
			}
			args[i] = v
		}
		mismatch := func() (dimension, error) {
			return fail("unit_mismatch", "incompatible types or units for "+call.Function)
		}
		switch call.Function {
		case "unavailable":
			if d.Status != "disabled" {
				return fail("compile", "unavailable marker is reserved for disabled definitions")
			}
			return shaped(d.Result.Unit, d.Result.Shape), nil
		case "averageEnergy", "nightEnergy", "tariffCost":
			if call.Function != "averageEnergy" {
				if e.Id != scopedRoot.Id || len(d.Dependencies) != 0 {
					return fail("compile", "scoped aggregate must be the sole observation")
				}
				item.scoped = true
			}
			if args[0] != seriesUnit("Wh") {
				return mismatch()
			}
			for _, arg := range call.Args[1:] {
				if arg.GetConstExpr() == nil {
					return fail("compile", "literal policy required")
				}
			}
			policy := call.Args[1].GetConstExpr().GetStringValue()
			switch call.Function {
			case "averageEnergy":
				if policy != "hour" && policy != "day" {
					return fail("compile", "hour or day required")
				}
				return unit("kWh"), nil
			case "tariffCost":
				if policy != "import" && policy != "export" {
					return fail("compile", "import or export required")
				}
				return unit("EUR"), nil
			default:
				a, e1 := time.Parse("15:04", policy)
				b, e2 := time.Parse("15:04", call.Args[2].GetConstExpr().GetStringValue())
				if e1 != nil || e2 != nil || a.Equal(b) {
					return fail("compile", "distinct HH:MM boundaries required")
				}
				if policy != d.Thresholds.NightStart || call.Args[2].GetConstExpr().GetStringValue() != d.Thresholds.NightEnd {
					return fail("compile", "night literals must match thresholds")
				}
				return unit("Wh"), nil
			}
		case "observedWindow":
			if e.Id != scopedRoot.Id || len(d.Dependencies) != 0 || args[0] != seriesUnit("Wh") || args[1] != unit("1") || args[2] != unit("1") {
				return mismatch()
			}
			for _, i := range []int{1, 2} {
				if call.Args[i].GetConstExpr() == nil {
					return fail("compile", "observation limits must be literals")
				}
			}
			days, share := call.Args[1].GetConstExpr().GetDoubleValue(), call.Args[2].GetConstExpr().GetDoubleValue()
			if days < 7 || days > 366 || days != float64(int(days)) || share <= 0.5 || share > 1 {
				return fail("compile", "observation requires 7..366 days and a majority threshold")
			}
			item.scoped = true
			return shaped("h", "range"), nil
		case "activeDuration":
			if args[0] != seriesUnit("W") || args[1] != unit("1") || call.Args[1].GetConstExpr() == nil || call.Args[1].GetConstExpr().GetDoubleValue() < 0 {
				return mismatch()
			}
			return unit("h"), nil
		case "coincidentEnergy":
			if e.Id != scopedRoot.Id || len(d.Dependencies) != 0 {
				return fail("compile", "scoped aggregate must be the sole observation")
			}
			item.scoped = true
			if args[0] != seriesUnit("Wh") || args[1] != seriesUnit("Wh") {
				return mismatch()
			}
			return unit("Wh"), nil
		case "sumEnergy":
			if args[0] != seriesUnit("Wh") {
				return mismatch()
			}
			return unit("Wh"), nil
		case "toKWh":
			if args[0] != unit("Wh") {
				return mismatch()
			}
			return unit("kWh"), nil
		case "toWh":
			if args[0] != unit("kWh") {
				return mismatch()
			}
			return unit("Wh"), nil
		case "toKW":
			if args[0] != unit("W") {
				return mismatch()
			}
			return unit("kW"), nil
		case "ratioPercent":
			if args[0] != args[1] || args[0].shape != "scalar" || args[0].money != 0 {
				return mismatch()
			}
			return unit("%"), nil
		case "extrema":
			if args[0] != seriesUnit("%") {
				return mismatch()
			}
			return shaped("%", "range"), nil
		case "timeMean", "peak":
			if call.Function == "timeMean" && args[0] == seriesUnit("%") {
				confirmed := false
				for _, a := range d.Assumptions {
					confirmed = confirmed || (a.Code == "percent_interval_semantics" && a.RequiresEvidence)
				}
				if !confirmed {
					return fail("evidence_required", "timeMean of percentages requires percent_interval_semantics evidence")
				}
			}
			if args[0].shape != "series" {
				return mismatch()
			}
			dim := args[0]
			dim.shape = "scalar"
			return dim, nil
		case "integrate":
			if args[0] != seriesUnit("W") || len(call.Args) != 3 {
				return mismatch()
			}
			id := call.Args[0].GetIdentExpr()
			if id == nil {
				return fail("compile", "integrate requires a declared power input")
			}
			policy := d.Inputs[id.Name].Integration
			method := call.Args[1].GetConstExpr()
			gap := call.Args[2].GetConstExpr()
			if policy == nil || method == nil || gap == nil || method.GetStringValue() != policy.Method || gap.GetInt64Value() != int64(policy.MaxGapSeconds) {
				return fail("compile", "integration literals must match explicit input policy")
			}
			return unit("Wh"), nil
		case "_+_", "_-_":
			if args[0] != args[1] || args[0].shape != "scalar" || args[0].money != 0 {
				return mismatch()
			}
			return args[0], nil
		case "_*_", "_/_":
			if args[0].shape != "scalar" || args[1].shape != "scalar" || args[0].money != 0 || args[1].money != 0 {
				return mismatch()
			}
			a, b := args[0], args[1]
			sign := 1
			if call.Function == "_/_" {
				sign = -1
				b.scale = 1 / b.scale
			}
			return dimension{energy: a.energy + sign*b.energy, hours: a.hours + sign*b.hours, money: a.money + sign*b.money, percent: a.percent + sign*b.percent, scale: a.scale * b.scale, shape: "scalar"}, nil
		case "-_":
			if args[0].shape != "scalar" || args[0].money != 0 {
				return mismatch()
			}
			return args[0], nil
		case "_<_", "_<=_", "_>_", "_>=_", "_==_", "_!=_":
			if args[0] != args[1] || (args[0].shape != "scalar" && args[0].shape != "bool") {
				return mismatch()
			}
			return boolDimension(), nil
		case "_&&_", "_||_":
			if args[0] != boolDimension() || args[1] != boolDimension() {
				return mismatch()
			}
			return boolDimension(), nil
		case "!_":
			if args[0] != boolDimension() {
				return mismatch()
			}
			return boolDimension(), nil
		case "_?_:_":
			if args[0] != boolDimension() || args[1] != args[2] {
				return mismatch()
			}
			return args[1], nil
		default:
			return fail("compile", "function not in cel-kpi/v1 kernel: "+call.Function)
		}
	}
	got, err := infer(checked.Expr, 1)
	if err != nil {
		return err
	}
	if got != shaped(d.Result.Unit, d.Result.Shape) {
		return problem("unit_mismatch", d.key(), "result", "formula type/unit does not match declared result")
	}
	item.env = env
	item.ast = ast
	return ctx.Err()
}
func Key(id string, version int) string { return id + "@" + strconv.Itoa(version) }

// ValidateManifest verifies a complete active generation, including every dependency.
// Evidence-dependent candidates remain blocked until a reviewed definition can be released.
func (c *Catalog) ValidateManifest(manifest map[string]Info) error {
	for id, info := range manifest {
		n := c.definitions[Key(id, info.Version)]
		if n == nil || info.ID != id || n.def.hash != info.Hash {
			return problem("unknown_reference", Key(id, info.Version), "manifest", "unknown version/hash")
		}
		if n.def.Status == "disabled" {
			return problem("disabled", n.def.key(), "status", "disabled definition")
		}
		for _, a := range n.def.Assumptions {
			if a.RequiresEvidence {
				return problem("evidence_required", n.def.key(), "assumptions", "release requires separately reviewed measurement evidence")
			}
		}
		for _, dep := range n.def.Dependencies {
			active, ok := manifest[dep.ID]
			if !ok || active.Version != dep.Version || active.Hash != dep.Hash {
				return problem("conflict", n.def.key(), "manifest", "active dependency does not match pin")
			}
		}
	}
	return nil
}
