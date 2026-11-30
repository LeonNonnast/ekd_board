# TASK-015: P5-T1 KPI-DSL, Schema und Spike

Status: Entscheidung und Strukturvertrag umgesetzt; lokale Gate-Ergebnisse unten. Orchestrator-/KPI-Review offen. Datum: 30.11.2026.

Umfang: [ADR-012](../adr/012-kpi-dsl.md), [Schema und synthetische Beispiele](../../contracts/kpi/README.md). Kein Engine-/CLI-/DB-/API-/UI-Anschluss. AGENTS.md und TRD-001 R04 führen bereits den angenommenen Anlagen-UUID-Kontoanker nach ADR-008 (b+c); keine erneute Identitätsänderung. ADR-006 enthält bereits die Nutzerergänzung zu Darstellungs-Presets.

## Methode und Grenzen

Temporärer, eigenständiger Go-Modul unter `internal/kpi/spike`, danach vollständig entfernt. Kein Branch/Commit, kein Zugriff auf Keys/Live-EKD oder raw-Verzeichnis. Reproduzierbarer Quelltext und Lockdateien unten sind ausschließlich ein Archiv des Versuchs, kein produktives Engine-Paket. Gemessen mit `go run .` und `testing.Benchmark`, einmaliger Messlauf (Go kalibriert die Iterationszahl), keine Statistik über mehrere unabhängige Läufe. CPU: 13th Gen Intel Core i9-13950HX; gemeinsam genutzte Linux/amd64-Umgebung, 32 sichtbare CPUs/GOMAXPROCS 32, Go 1.27.4. Keine Parallelbenchmarks.

35.040 nichtnegative float64-Werte je Reihe = 365 × 96 Viertelstunden. Das ist ein synthetisches Nicht-Schaltjahr, keine Behauptung über reale Jahresvollständigkeit. pv=250 Wh, imported=50 Wh, load=250 Wh je Bucket; soc=i modulo 101. E01 erwartet 8760 kWh, E09 20 %, B05 min 0/max 100 %. Der Benchmark prüft keine UTC-Intervalle, Lücken oder Qualitätsfortpflanzung. Die YAML-Beispiele enthalten dagegen explizite Zeitintervalle; sie wurden hier strukturell validiert, noch nicht von einer Produktionsengine ausgeführt.

Compile misst CEL-Parsing/Typprüfung und den minimalen Dimensionspass; Umgebungserstellung und Program-Erzeugung sind ausgeschlossen. Eval misst Program.Eval einschließlich CEL-Reihenadapter und eigener Aggregationsschleifen, ohne I/O/DB/YAML. Kompilierte Programme werden wiederverwendet; alle drei Programme erhalten ein CEL-Kostenlimit von 1.000.000. Eigene Schleifen prüfen nur Punktzahl und endliche Werte, noch keine gemeinsame Deadline/Arbeitskosten. Deshalb sind die Zahlen keine Sicherheits- oder Produktionsperformance-Abnahme.

| KPI | Formel | Compile ns/op | Compile B/op | Eval ns/op | Eval B/op |
|---|---|---:|---:|---:|---:|
| E01 | `toKWh(sumEnergy(pv))` | 14342 | 14312 | 1255269 | 843690 |
| E09 | `ratioPercent(sumEnergy(imported), sumEnergy(load))` | 21630 | 21031 | 2473667 | 1687251 |
| B05 | `extrema(soc)` | 10246 | 11000 | 1249383 | 841265 |

Die hohen Allokationszahlen stammen aus der elementweisen CEL-list<double>-Anbindung; typisierte unveränderliche Serienhandles sind vor Produktion zu messen. Es wurde kein Vorsprung gegenüber Expr/einem eigenen Parser gemessen.

Negativfälle tatsächlich abgelehnt: `sumEnergy(soc)` durch Dimensionspass; `ratioPercent(sumEnergy(pv), extrema(soc))` durch CEL-Typprüfung; `now()` als unbekannte Funktion; `pv.map(x,x)` wegen deaktivierter Makros; `pv + soc` durch AST-Whitelist. Ein Nullnenner-Guard ist im Binding vorhanden, aber nicht separat gemessen/getestet; vollständige fachliche Negativtests folgen P5-T2.

## Abhängigkeiten und Lizenzen

`go list -deps .`: 173 kompilierte Pakete einschließlich Standardbibliothek; acht externe Module einschließlich CEL. `go list -m all` enthält 18 externe Module einschließlich Test-/Tool-Graph; das ist keine Liste gelinkter Laufzeitabhängigkeiten. Expr 1.17.8 wurde nur per Moduldownload/Quellinspektion geprüft: go.mod ohne require-Einträge, MIT; kein Expr-Laufzeitbenchmark.

| Tatsächlich kompilierter externer Modul | Pin | Lizenz laut Modulquelle |
|---|---|---|
| github.com/google/cel-go | v0.31.0 | Apache-2.0 + BSD-3-Clause (proto.Equal-Anteil) |
| cel.dev/expr | v0.25.1 | Apache-2.0 |
| github.com/antlr4-go/antlr/v4 | v4.13.1 | BSD-3-Clause |
| go.yaml.in/yaml/v3 | v3.0.4 | MIT/Apache-2.0 |
| golang.org/x/exp | v0.0.0-20240823005443-9b4947da3948 | BSD-3-Clause |
| google.golang.org/genproto/googleapis/api | v0.0.0-20240826202546-f6391c0de4c7 | Apache-2.0 |
| google.golang.org/genproto/googleapis/rpc | gleicher Pin wie api | Apache-2.0 |
| google.golang.org/protobuf | v1.36.10 | BSD-3-Clause |

Lizenzen im heruntergeladenen Go-Modulcache gelesen. Proprietäre Nutzung ist mit deren Hinweispflichten vereinbar; Notices des Produktgraphen werden erst bei dessen Erweiterung in P5-T2 aktualisiert. Der temporäre Modulgraph bestand `go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...` mit „No vulnerabilities found“. Das ersetzt keine spätere Prüfung des zusammengeführten Produktgraphen.

## Reproduktion des entfernten Versuchs

In einem leeren temporären Verzeichnis die folgenden drei Blöcke als main.go, go.mod und go.sum ablegen; dann `go mod verify` und `go run .`. Ergebnisse hängen von CPU/Last/Go-Version ab. Kein Providerzugang erforderlich. Der Go-Prozess liest lediglich CPU-Metadaten der lokalen Testmaschine; die deklarierte Formel besitzt diesen Zugriff nicht.

### main.go

```go
package main

import (
 "fmt"
 "math"
 "os"
 "runtime"
 "testing"

 "github.com/google/cel-go/cel"
 "github.com/google/cel-go/common/types"
 "github.com/google/cel-go/common/types/ref"
 "github.com/google/cel-go/common/types/traits"
 exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

// Minimal, intentionally incomplete dimension checker for the three spike formulas.
func dimension(e *exprpb.Expr) (string, error) {
 if id := e.GetIdentExpr(); id != nil {
  switch id.Name { case "pv", "imported", "load": return "energySeries",nil; case "soc": return "percentSeries",nil }
 }
 if c := e.GetCallExpr(); c != nil {
  signatures := map[string][]string{
   "sumEnergy": {"energy", "energySeries"}, "toKWh": {"energyKWh", "energy"},
   "ratioPercent": {"percent", "energy", "energy"}, "extrema": {"percentRange", "percentSeries"},
  }
  s,ok := signatures[c.Function]; if !ok || len(c.Args)!=len(s)-1 { return "",fmt.Errorf("forbidden function/arity: %s",c.Function) }
  for i,a := range c.Args { d,err:=dimension(a); if err!=nil { return "",err }; if d!=s[i+1] { return "",fmt.Errorf("%s argument %d: want %s, got %s",c.Function,i+1,s[i+1],d) } }
  return s[0],nil
 }
 return "",fmt.Errorf("forbidden AST node %d",e.Id)
}

func aggregate(mode string) func(ref.Val) ref.Val {
 return func(v ref.Val) ref.Val {
  l:=v.(traits.Lister); n:=int(l.Size().(types.Int)); if n==0 || n>35040 { return types.NewErr("point limit") }
  sum,lo,hi:=0.0,math.Inf(1),math.Inf(-1)
  for i:=0;i<n;i++ { x:=float64(l.Get(types.Int(i)).(types.Double)); if math.IsNaN(x)||math.IsInf(x,0) { return types.NewErr("nonfinite") }; sum+=x; lo=math.Min(lo,x); hi=math.Max(hi,x) }
  if mode=="sum" { return types.Double(sum) }
  return types.NewStringInterfaceMap(types.DefaultTypeAdapter,map[string]interface{}{"min":lo,"max":hi})
 }
}
func must(err error) { if err!=nil { panic(err) } }
func main() {
 env,err:=cel.NewEnv(cel.ClearMacros(),
  cel.Variable("pv",cel.ListType(cel.DoubleType)),cel.Variable("imported",cel.ListType(cel.DoubleType)),cel.Variable("load",cel.ListType(cel.DoubleType)),cel.Variable("soc",cel.ListType(cel.DoubleType)),
  cel.Function("sumEnergy",cel.Overload("sum_energy",[]*cel.Type{cel.ListType(cel.DoubleType)},cel.DoubleType,cel.UnaryBinding(aggregate("sum")))),
  cel.Function("toKWh",cel.Overload("to_kwh",[]*cel.Type{cel.DoubleType},cel.DoubleType,cel.UnaryBinding(func(v ref.Val) ref.Val { return types.Double(float64(v.(types.Double))/1000) }))),
  cel.Function("ratioPercent",cel.Overload("ratio_percent",[]*cel.Type{cel.DoubleType,cel.DoubleType},cel.DoubleType,cel.BinaryBinding(func(a,b ref.Val) ref.Val { if b==types.Double(0) { return types.NewErr("zero denominator") }; return types.Double(float64(a.(types.Double))/float64(b.(types.Double))*100) }))),
  cel.Function("extrema",cel.Overload("extrema_percent",[]*cel.Type{cel.ListType(cel.DoubleType)},cel.MapType(cel.StringType,cel.DoubleType),cel.UnaryBinding(aggregate("range")))),
 ); must(err)
 fmt.Printf("Go=%s OS=%s ARCH=%s CPUs=%d GOMAXPROCS=%d\n",runtime.Version(),runtime.GOOS,runtime.GOARCH,runtime.NumCPU(),runtime.GOMAXPROCS(0))
 cpu,err:=os.ReadFile("/proc/cpuinfo"); must(err); _=cpu
 n:=35040; pv,imp,load,soc:=make([]float64,n),make([]float64,n),make([]float64,n),make([]float64,n)
 for i:=0;i<n;i++ { pv[i]=250; imp[i]=50; load[i]=250; soc[i]=float64(i%101) }
 activation:=map[string]interface{}{"pv":pv,"imported":imp,"load":load,"soc":soc}
 for _,tc:=range []struct{id,formula string}{{"E01","toKWh(sumEnergy(pv))"},{"E09","ratioPercent(sumEnergy(imported), sumEnergy(load))"},{"B05","extrema(soc)"}} {
  compile:=func() *cel.Ast { a,iss:=env.Compile(tc.formula); must(iss.Err()); _,err:=dimension(a.Expr()); must(err); return a }
  a:=compile(); prog,err:=env.Program(a,cel.CostLimit(1000000)); must(err)
  out,_,err:=prog.Eval(activation); must(err)
  cb:=testing.Benchmark(func(b *testing.B){for i:=0;i<b.N;i++ {compile()}})
  eb:=testing.Benchmark(func(b *testing.B){for i:=0;i<b.N;i++ {_,_,err:=prog.Eval(activation); must(err)}})
  fmt.Printf("%s formula=%s result=%v compile=%s compile_mem=%s eval=%s eval_mem=%s\n",tc.id,tc.formula,out,cb.String(),cb.MemString(),eb.String(),eb.MemString())
 }
 for _,formula:=range []string{"sumEnergy(soc)","ratioPercent(sumEnergy(pv), extrema(soc))","now()","pv.map(x,x)","pv + soc"} {
  a,iss:=env.Compile(formula); err:=iss.Err(); if err==nil { _,err=dimension(a.Expr()) }; if err==nil {panic("accepted negative case")}; fmt.Printf("reject %s: %v\n",formula,err)
 }
}
```

### go.mod

```text
module kpi-spike

go 1.27.4

require (
	github.com/google/cel-go v0.31.0
	google.golang.org/genproto/googleapis/api v0.0.0-20240826202546-f6391c0de4c7
)

require (
	cel.dev/expr v0.25.1 // indirect
	github.com/antlr4-go/antlr/v4 v4.13.1 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/exp v0.0.0-20240823005443-9b4947da3948 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240826202546-f6391c0de4c7 // indirect
	google.golang.org/protobuf v1.36.10 // indirect
)
```

### go.sum

```text
cel.dev/expr v0.25.1 h1:1KrZg61W6TWSxuNZ37Xy49ps13NUovb66QLprthtwi4=
cel.dev/expr v0.25.1/go.mod h1:hrXvqGP6G6gyx8UAHSHJ5RGk//1Oj5nXQ2NI02Nrsg4=
github.com/antlr4-go/antlr/v4 v4.13.1 h1:SqQKkuVZ+zWkMMNkjy5FZe5mr5WURWnlpmOuzYWrPrQ=
github.com/antlr4-go/antlr/v4 v4.13.1/go.mod h1:GKmUxMtwp6ZgGwZSva4eWPC5mS6vUAmOABFgjdkM7Nw=
github.com/google/cel-go v0.31.0 h1:H0bhpFTqOvmHrBGrWKp7ZlhBm5Hh8PYUEXnwxT1LL7A=
github.com/google/cel-go v0.31.0/go.mod h1:X0bD6iVNR8pkROSOoHVdgTkzmRcosof7WQqCD6wcMc8=
github.com/google/go-cmp v0.7.0 h1:wk8382ETsv4JYUZwIsn6YpYiWiBsYLSJiTsyBybVuN8=
github.com/google/go-cmp v0.7.0/go.mod h1:pXiqmnSA92OHEEa9HXL2W4E7lf9JzCmGVUdgjX3N/iU=
go.yaml.in/yaml/v3 v3.0.4 h1:tfq32ie2Jv2UxXFdLJdh3jXuOzWiL1fo0bu/FbuKpbc=
go.yaml.in/yaml/v3 v3.0.4/go.mod h1:DhzuOOF2ATzADvBadXxruRBLzYTpT36CKvDb3+aBEFg=
golang.org/x/exp v0.0.0-20240823005443-9b4947da3948 h1:kx6Ds3MlpiUHKj7syVnbp57++8WpuKPcR5yjLBjvLEA=
golang.org/x/exp v0.0.0-20240823005443-9b4947da3948/go.mod h1:akd2r19cwCdwSwWeIdzYQGa/EZZyqcOdwWiwj5L5eKQ=
golang.org/x/text v0.22.0 h1:bofq7m3/HAFvbF51jz3Q9wLg3jkvSPuiZu/pD1XwgtM=
golang.org/x/text v0.22.0/go.mod h1:YRoo4H8PVmsu+E3Ou7cqLVH8oXWIHVoX0jqUWALQhfY=
google.golang.org/genproto/googleapis/api v0.0.0-20240826202546-f6391c0de4c7 h1:YcyjlL1PRr2Q17/I0dPk2JmYS5CDXfcdb2Z3YRioEbw=
google.golang.org/genproto/googleapis/api v0.0.0-20240826202546-f6391c0de4c7/go.mod h1:OCdP9MfskevB/rbYvHTsXTtKC+3bHWajPdoKgjcYkfo=
google.golang.org/genproto/googleapis/rpc v0.0.0-20240826202546-f6391c0de4c7 h1:2035KHhUv+EpyB+hWgJnaWKJOdX1E95w2S8Rr4uWKTs=
google.golang.org/genproto/googleapis/rpc v0.0.0-20240826202546-f6391c0de4c7/go.mod h1:UqMtugtsSgubUsoxbuAoiCXvqvErP7Gf0so0mK9tHxU=
google.golang.org/protobuf v1.36.10 h1:AYd7cD/uASjIL6Q9LiTjz8JLcrh/88q5UObnmY3aOOE=
google.golang.org/protobuf v1.36.10/go.mod h1:HTf+CrKn2C3g5S8VImy6tdcUvCska2kB7j23XfzDpco=
gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405 h1:yhCVgyC4o1eVCa2tZl7eS0r+SDo693bJlVdllGtEeKM=
gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405/go.mod h1:Co6ibVJAznAaIkqp8huTwlJQCZ016jof/cbN4VW5Yz0=
```

## Lokale Gates

Ausgeführt mit dem vorgegebenen Node-PATH, `node --version` = v24.22.1:

- `make format-check vet lint test web-check build vuln`: Exit 0. Enthält gofmt-Prüfung, go vet, golangci-lint (0 issues), Go-Race-Tests, QR-Prüfung, npm ci, Vue-Typen, ESLint, i18n-/Kontrast-Lint, 53 Vitest-Tests in 6 Dateien, Web-Build, Go-Build und govulncheck (keine gefundenen Schwachstellen).
- Vorhandene Web-ESLint-Warnungen: 86, keine Fehler; npm meldet zusätzlich DEP0169 zu url.parse. Keine Regeln geändert/abgeschwächt. Go-DB-Tests ohne TEST_DATABASE_URL überspringen ihre Integration ausdrücklich.
- Draft-2020-12-Metaschema-Prüfung sowie alle drei YAML-Beispiele gültig (Python jsonschema 4.19.2, PyYAML 6.0.3). Elf manipulierte Dokumente abgelehnt: unbekanntes Feld, fehlendes DE, falsche Einheit, active-Status, Version 0, fehlende Vektoren, zu lange Formel, Integration an Energieinput, Coverage >1, keine Inputs/Dependencies und Float-Geldwert. Beispiele außerdem ohne YAML-Aliase/Anker geprüft.
- `git diff --check`: Exit 0; lokale Markdown-Links der neuen Dokumente auf existierende Ziele geprüft.

Keine DB-/UI-Änderung, daher kein zusätzlicher postgres-test/E2E-/Screenshotlauf. Kein GitHub-CI-/Deployment-Nachweis, kein Commit/Push. Keine neue Pflichtvariable und keine Railway-Änderung. P5-T2 bleibt für produktive Engine, Migration, CLI, Validator-Abhängigkeit, vollständige Ressourcen-/Fachtests zuständig; P5-T3 für Katalog/API. Externe 1.0.0-Blocker unverändert; Herkunftsfreigabe bleibt separat gesperrt.
