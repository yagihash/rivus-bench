package axes

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// Dir is the tree of a language below the root: axes/<lang>/{fixtures,truth,_meta.json}.
func Dir(root, lang string) string { return filepath.Join(root, "axes", lang) }

// TablesDir is where the tables of a language are.
func TablesDir(root, lang string) string { return filepath.Join(root, "templates", lang, "axes") }

// TypeSlots are the slots of one type of a language.
type TypeSlots struct {
	T, N, L, Src, Sink, K, K2 string
	// Parse is the format of {PARSE:x}, the expression that reads the text in x as the type. It is "" where no table has the slot.
	Parse string
}

// lang is what the generator knows of a language: its file, the types, and how a file is written. Go, Dart and Rust.
type lang struct {
	file       string
	types      map[string]TypeSlots
	render     func(id string, bodies []pairBody) ([]byte, error) // the fixture file, before the probes
	probe      func(src []byte) ([]byte, []string)                // puts the entry probes of the language in it
	driverFile string                                             // the other file of a fixture: main.go, main.dart
	driver     func(funcs []string) []byte                        // the driver of a fixture with these pair functions
	// more files of a fixture, by name (Rust: its Cargo.toml; Go: go.mod and go.sum of a fixture that is a module of its own)
	extras func(root string, f Fixture) (map[string][]byte, error)
}

// pairBody is the text of the functions of one type, with the slots filled.
type pairBody struct {
	typ     string
	imports []string
	decls   []string
	funcs   []pairFunc
}

// pairFunc is one function of a pair: its name and its body.
type pairFunc struct {
	name  string
	lines []string
}

// header is the comment above the functions of the fixture id.
func header(id string, bodies []pairBody) string {
	if len(bodies) > 0 && len(bodies[0].funcs) > 2 {
		return "// " + id + ": for each type a flow function and two controls, each of which differs from it in one line."
	}
	return "// " + id + ": for each type a flow function and its control, which differs from it in one line."
}

var langs = map[string]lang{"go": {
	file:       "fixture.go",
	probe:      gen.InsertProbes,
	driverFile: "main.go",
	types: map[string]TypeSlots{
		"int":    {"int", "Int", "int", "source()", "sink", "20", "30", ""},
		"string": {"string", "String", "string", "sourceString()", "sinkString", `"c20"`, `"c30"`, ""},
	},
	render: renderGo,
	driver: fixedDriver(goDriver),
	extras: func(root string, f Fixture) (map[string][]byte, error) {
		if !goOwnModule(f.Axis) {
			return nil, nil
		}
		return goModuleFiles(root, f.Axis)
	},
}, "dart": {
	file:       "fixture.dart",
	probe:      gen.FillProbes,
	driverFile: "main.dart",
	types: map[string]TypeSlots{
		"int":    {"int", "Int", "int", "source()", "sink", "20", "30", "int.parse(%s)"},
		"string": {"String", "String", "string", "sourceString()", "sinkString", "'c20'", "'c30'", "%s"},
	},
	render: renderDart,
	driver: fixedDriver(dartDriver),
}, "rust": {
	file:       "fixture.rs",
	probe:      gen.FillProbesRust,
	driverFile: "main.rs",
	types: map[string]TypeSlots{
		"int":    {"i64", "Int", "int", "source()", "sink", "20", "30", "%s.parse::<i64>().unwrap()"},
		"string": {"String", "String", "string", "source_string()", "sink_string", `"c20".to_string()`, `"c30".to_string()`, "%s"},
	},
	render: renderRust,
	driver: rustDriver,
	extras: func(_ string, f Fixture) (map[string][]byte, error) {
		return map[string][]byte{"Cargo.toml": rustCargoToml(f.ID)}, nil
	},
}}

// fixedDriver is a driver that runs whatever functions the fixture file lists, so it is the same for every set of functions.
func fixedDriver(src string) func([]string) []byte {
	return func([]string) []byte { return []byte(src) }
}

func fill(lines []string, s TypeSlots) []string {
	r := strings.NewReplacer("{T}", s.T, "{N}", s.N, "{L}", s.L, "{U}", strings.ToUpper(s.L), "{SRC}", s.Src, "{SINK}", s.Sink, "{K}", s.K, "{K2}", s.K2)
	out := make([]string, len(lines))
	for i, l := range lines {
		// With no Parse the slot stays, and the fixture does not parse.
		if s.Parse != "" {
			l = parseRE.ReplaceAllString(l, fmt.Sprintf(s.Parse, "${1}"))
		}
		out[i] = r.Replace(l)
	}
	return out
}

func renderGo(id string, bodies []pairBody) ([]byte, error) {
	var b strings.Builder
	imps := []string{}
	for _, p := range bodies {
		for _, i := range p.imports {
			if !slices.Contains(imps, i) {
				imps = append(imps, i)
			}
		}
	}
	if len(imps) == 0 {
		b.WriteString("package main\n\nimport rt \"github.com/yagihash/rivus-bench/harness/rt/go\"\n")
	} else {
		slices.Sort(imps)
		b.WriteString("package main\n\nimport (\n")
		for _, i := range imps {
			fmt.Fprintf(&b, "\t%q\n", i)
		}
		b.WriteString("\n\trt \"github.com/yagihash/rivus-bench/harness/rt/go\"\n)\n")
	}
	b.WriteString("\n" + header(id, bodies) + "\n")
	var names []string
	for _, p := range bodies {
		if len(p.decls) > 0 {
			b.WriteString("\n" + strings.Join(p.decls, "\n") + "\n")
		}
		for _, f := range p.funcs {
			fmt.Fprintf(&b, "\nfunc %s() {\n", f.name)
			for _, l := range f.lines {
				b.WriteString("\t" + l + "\n")
			}
			b.WriteString("}\n")
			names = append(names, f.name)
		}
	}
	b.WriteString("\nvar flowVariants = map[string]func(){\n")
	for _, n := range names {
		fmt.Fprintf(&b, "\t%q: %s,\n", n, n)
	}
	b.WriteString("}\n")
	return []byte(b.String()), nil
}

// Fixture is one fixture of the set: the table it is rendered from and its variant.
type Fixture struct {
	ID      string
	Axis    string
	Variant Variant
	Types   []string // the types of its pairs, in the order of the rows (Table.PairTypes)
}

// Fixtures lists the fixtures of the tables of lang (the variants with a body), in the order of its plan.
func Fixtures(lang string, tables map[string]Table) []Fixture {
	var out []Fixture
	for _, p := range PlanFor(lang) {
		for _, v := range tables[p.Axis].Variants {
			if v.NA == "" {
				out = append(out, Fixture{ID: ID(p.Axis, v.Name), Axis: p.Axis, Variant: v, Types: tables[p.Axis].PairTypes()})
			}
		}
	}
	return out
}

// Generate renders the fixtures of lang from templates/<lang>/axes: the files by path relative to the root. With no table it renders
// nothing.
func Generate(root, name string) (map[string][]byte, []string) {
	l, ok := langs[name]
	if !ok {
		return nil, []string{fmt.Sprintf("axes: no generator for -lang %s yet", name)}
	}
	tables, err := Load(TablesDir(root, name))
	if err != nil {
		return nil, []string{err.Error()}
	}
	if errs := Validate(name, tables); len(errs) > 0 {
		return nil, errs
	}
	files := map[string][]byte{}
	var errs []string
	for _, f := range Fixtures(name, tables) {
		var bodies []pairBody
		var funcs []string
		for _, typ := range f.Types {
			s := l.types[typ]
			p := pairBody{typ: typ}
			for _, b := range f.Variant.Bodies() {
				p.funcs = append(p.funcs, pairFunc{FuncName(b.Role, typ), fill(b.Lines, s)})
				funcs = append(funcs, FuncName(b.Role, typ))
			}
			p.decls = fill(f.Variant.Decls, s)
			p.imports = f.Variant.Imports
			bodies = append(bodies, p)
		}
		src, err := l.render(f.ID, bodies)
		if err != nil {
			errs = append(errs, f.ID+": "+err.Error())
			continue
		}
		probed, perrs := l.probe(src)
		for _, e := range perrs {
			errs = append(errs, f.ID+": "+e)
		}
		dir := filepath.Join("axes", name, "fixtures", f.ID)
		files[filepath.Join(dir, l.file)], files[filepath.Join(dir, l.driverFile)] = probed, l.driver(funcs)
		if l.extras != nil {
			extras, err := l.extras(root, f)
			if err != nil {
				errs = append(errs, f.ID+": "+err.Error())
			}
			for name, b := range extras {
				files[filepath.Join(dir, name)] = b
			}
		}
	}
	return files, errs
}

// Write writes the generated files and removes the fixture directories that no table makes any more. With no files and no tree it
// writes nothing.
func Write(root, lang string, files map[string][]byte) error {
	fx := filepath.Join(Dir(root, lang), "fixtures")
	if _, err := os.Stat(fx); os.IsNotExist(err) && len(files) == 0 {
		return nil
	}
	want := map[string]bool{}
	for p := range files {
		want[filepath.Base(filepath.Dir(p))] = true
	}
	ents, err := os.ReadDir(fx)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range ents {
		if e.IsDir() && !want[e.Name()] {
			if err := os.RemoveAll(filepath.Join(fx, e.Name())); err != nil {
				return err
			}
		}
	}
	for _, p := range sortedKeys(files) {
		to := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if old, err := os.ReadFile(to); err == nil && bytes.Equal(old, files[p]) {
			continue // idempotent: an unchanged file is not touched
		}
		if err := os.WriteFile(to, files[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// CheckTree checks the tables, and that the committed fixtures are what a generation makes now.
func CheckTree(root, lang string) []string {
	files, errs := Generate(root, lang)
	if len(errs) > 0 {
		return errs
	}
	fx := filepath.Join(Dir(root, lang), "fixtures")
	ents, err := os.ReadDir(fx)
	if err != nil && !os.IsNotExist(err) {
		return []string{err.Error()}
	}
	have := map[string]bool{}
	for _, e := range ents {
		if e.IsDir() {
			have[e.Name()] = true
		}
	}
	for _, p := range sortedKeys(files) {
		if b, err := os.ReadFile(filepath.Join(root, p)); err != nil || !bytes.Equal(b, files[p]) {
			errs = append(errs, p+": is not what `harness gen-axes` writes")
		}
		delete(have, filepath.Base(filepath.Dir(p)))
	}
	for d := range have {
		errs = append(errs, filepath.Join("axes", lang, "fixtures", d)+": no table makes this fixture")
	}
	sort.Strings(errs)
	return errs
}

func sortedKeys[V any](m map[string]V) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

const goDriver = `// Code generated by harness gen-axes; DO NOT EDIT.
//
// The driver of one axes fixture. With -flows 6,-1 it runs each function of flowVariants once for each source value and writes
// {"flows":{"<function>":[[[<values the sink got in one run>...]...] per source value]},"strings":{...}} to stdout, like the driver of a
// fixture does (docs/SPEC.md §4); on an error nothing is written and the message goes to stderr, exit status 1.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// source and sink are the ends of the value-flow functions, and sourceString and sinkString those of the string ones.
func source() int          { return rt.Source() }
func sink(v int)           { rt.Sink(v) }
func sourceString() string { return rt.SourceString() }
func sinkString(v string)  { rt.SinkString(v) }

func main() {
	flows := flag.String("flows", "", "run the flow functions with these source values, such as -1,6,-37")
	flag.Parse()
	ss, err := rt.ParseSources(*flows)
	var o map[string][][][]int
	if err == nil {
		o, err = rt.RunFlows(flowVariants, ss)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b, _ := json.Marshal(map[string]any{"flows": o, "strings": rt.StringFlows()})
	fmt.Println(string(b))
}
`

// SlotsOf is the slots of type typ ("int", "string") in lang, for a set that fills its templates the way this one does (G29).
func SlotsOf(lang, typ string) (TypeSlots, bool) {
	l, ok := langs[lang]
	if !ok {
		return TypeSlots{}, false
	}
	s, ok := l.types[typ]
	return s, ok
}

// GoDriver, DartDriver and RustCargoToml are the driver of a Go or Dart fixture and the manifest of a Rust one, which the codegen set
// (G29) uses as they are.
const (
	GoDriver   = goDriver
	DartDriver = dartDriver
)

// RustCargoToml is the Cargo.toml of a Rust fixture of the id.
func RustCargoToml(id string) []byte { return rustCargoToml(id) }
