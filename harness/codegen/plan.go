package codegen

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Shapes are the shapes of the plan, in order; Keyed are the ones that have a unit for each constant key.
var (
	Shapes = []string{"passthru", "call", "accessor", "copy", "format", "encode", "decode", "dispatch", "table", "nested"}
	Keyed  = []string{"encode", "decode"}
	Keys   = []string{"alpha", "beta"}
	Types  = []string{"int", "string"}
)

// PlanShape is one shape of a language and its mechanisms, in order. A mechanism that a language lacks has no cell (SPEC §12).
type PlanShape struct {
	Shape      string
	Mechanisms []string
}

// goShapes is how many of the shapes the Go plan has so far (the cells of a shape are planned when the shape is delivered, with its templates,
// fixtures and truth, so that no cell is todo): all of them but nested (which is Rust only).
var goShapes = 9

// dartShapes is the same for Dart: passthru, call, accessor, copy, format, encode, decode, dispatch and table: all of them.
var dartShapes = 9

// rustMechanisms are the mechanisms (of the plan's five) that have templates: a mechanism joins them with its tables, fixtures and truth, so
// that no cell is todo. Every shape is delivered. The Rust plan has 30 cells when all the mechanisms are.
var rustMechanisms = []string{"macro-rules", "macro-item", "macro-collapse", "derive"}

// deriveShapes are the shapes whose derive cell is delivered so far (a stack of pull requests adds them with their tables, fixtures and truth, so
// that no cell is todo); the last one removes this list.
var deriveShapes = []string{"passthru", "call", "accessor", "copy", "format", "encode"}

// PlanFor is the cells of lang: for Rust the delivered ones (30 of the full plan), and for Go and Dart the 18 of the full plan as far as goShapes and dartShapes have them.
func PlanFor(lang string) []PlanShape {
	eight := Shapes[:8] // every shape but table and nested
	var out []PlanShape
	switch lang {
	case "rust":
		for _, s := range eight {
			m := []string{"macro-rules", "macro-item"}
			if s == "call" || s == "dispatch" {
				m = append(m, "macro-collapse")
			}
			out = append(out, PlanShape{s, append(m, "derive")})
		}
		out = append(out, PlanShape{"table", []string{"macro-item", "derive"}}, PlanShape{"nested", []string{"macro-rules", "macro-collapse"}})
		var kept []PlanShape
		for _, p := range out {
			var ms []string
			for _, m := range p.Mechanisms {
				if slices.Contains(rustMechanisms, m) && (m != "derive" || slices.Contains(deriveShapes, p.Shape)) {
					ms = append(ms, m)
				}
			}
			if len(ms) > 0 {
				kept = append(kept, PlanShape{p.Shape, ms})
			}
		}
		out = kept
	case "dart", "go":
		m := []string{"part-fn", "part-mixin"}
		if lang == "go" {
			m = []string{"generate-func", "generate-method"}
		}
		n := 9
		switch lang {
		case "go":
			n = goShapes
		case "dart":
			n = dartShapes
		}
		for _, s := range Shapes[:n] {
			out = append(out, PlanShape{s, m})
		}
	}
	return out
}

// Unit is what a pair is made for: a type, and for a keyed shape a constant key.
type Unit struct{ Type, Key string }

// Units are the units of a shape, in the order of the rows.
func Units(shape string) []Unit {
	var out []Unit
	for _, t := range Types {
		if !slices.Contains(Keyed, shape) {
			out = append(out, Unit{Type: t})
			continue
		}
		for _, k := range Keys {
			out = append(out, Unit{t, k})
		}
	}
	return out
}

// Name is the unit in a row id: int, or int--alpha.
func (u Unit) Name() string {
	if u.Key == "" {
		return u.Type
	}
	return u.Type + "--" + u.Key
}

// Other is the key that a control uses in place of the unit's.
func (u Unit) Other() string {
	for _, k := range Keys {
		if k != u.Key {
			return k
		}
	}
	return ""
}

// FlowFunc and CtrlFunc are the functions of the pair of a unit.
func FlowFunc(u Unit) string { return "flow_" + strings.ReplaceAll(u.Name(), "--", "_") }

// CtrlFunc is the control of the pair of a unit.
func CtrlFunc(u Unit) string { return "ctrl_" + strings.ReplaceAll(u.Name(), "--", "_") }

// RowID is the id of the row of the flow (or control) function of a unit: int--flow, int--alpha--ctrl.
func RowID(u Unit, flow bool) string {
	if flow {
		return u.Name() + "--flow"
	}
	return u.Name() + "--ctrl"
}

// ID is the id of the fixture of a mechanism of a shape, and PairID that of the pair of a unit.
func ID(shape, mechanism string) string { return shape + "--" + mechanism }

// PairID is the id of the pair of unit u of the fixture id.
func PairID(id string, u Unit) string { return id + "--" + u.Name() }

// Table is templates/<lang>/codegen/<shape>.json.
type Table struct {
	Shape    string    `json:"shape"`
	Variants []Variant `json:"variants"`
}

// Variant is the fixture of one mechanism of a shape. A mechanism that the language cannot express has NA (the reason) and nothing
// else. Any other has Flow and Ctrl, the bodies of flow_<unit> and ctrl_<unit> (they differ in one line, and each has one {SRC} and one
// {SINK}), and
//   - Head, lines after the imports of the hand-written file, once (Dart: `part 'fixture.g.dart';`);
//   - Decls, the hand-written declarations that a unit uses, once for each type (a type, a `//go:generate` line, a macro invocation; the units of a keyed shape share the type's);
//   - Gen, the other files of the fixture: the generated ones (fixture_gen.go, fixture.g.dart) and the generator input (Rust's pm/ crate);
//   - Mark, the text that the `gen` position of a row points at, searched in the file MarkFile (the hand-written file when empty), and MarkAfter,
//     the text of the unit's own declaration that it is searched after (when the mark itself has no slot, the first match is the first type's);
//   - ImplicitCalls, the kinds of implicit call that the fixture makes (SPEC §3). A listed kind that is not observed is allowed; an
//     implicit call that no listed kind claims fails the take.
//
// Slots: {T} {N} {L} {SRC} {SINK} {K} {K2} as in the axes set, {I} (the first letter of the type: i or s, so that a name made with it has the
// same length in each unit), and {KEY} and {OKEY} (the unit's key and the other one, keyed shapes only).
// `source` and `sink` are only in the hand-written file: Gen has no slot {SRC} or {SINK} and no call of either.
type Variant struct {
	Name          string    `json:"name"`
	NA            string    `json:"n_a,omitempty"`
	Head          []string  `json:"head,omitempty"`
	Decls         []string  `json:"decls,omitempty"`
	Flow          []string  `json:"flow,omitempty"`
	Ctrl          []string  `json:"ctrl,omitempty"`
	Gen           []GenFile `json:"gen,omitempty"`
	Mark          string    `json:"mark,omitempty"`
	MarkFile      string    `json:"mark_file,omitempty"`
	MarkAfter     string    `json:"mark_after,omitempty"`
	ImplicitCalls []string  `json:"implicit_calls,omitempty"`
}

// GenFile is a file of a fixture besides the hand-written one: Name (below the fixture's directory), Head once, then Lines for each unit.
type GenFile struct {
	Name  string   `json:"name"`
	Head  []string `json:"head,omitempty"`
	Lines []string `json:"lines,omitempty"`
}

// Load reads the tables of dir (templates/<lang>/codegen), by shape. A missing directory has no tables.
func Load(dir string) (map[string]Table, error) {
	ents, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]Table{}
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var t Table
		d := json.NewDecoder(strings.NewReader(string(b)))
		d.DisallowUnknownFields()
		if err := d.Decode(&t); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		if t.Shape+".json" != e.Name() {
			return nil, fmt.Errorf("%s: the shape is %q, and the file is named for it", e.Name(), t.Shape)
		}
		out[t.Shape] = t
	}
	return out, nil
}

var (
	nameRE   = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	slotRE   = regexp.MustCompile(`\{[A-Z0-9]+\}`)
	endCalls = regexp.MustCompile(`\b(source|sink)(_string|String)?\(`)
	slots    = map[string]bool{"{T}": true, "{N}": true, "{L}": true, "{SRC}": true, "{SINK}": true, "{K}": true, "{K2}": true, "{KEY}": true, "{OKEY}": true, "{I}": true}
)

// Validate checks the tables of lang against its plan: a shape and the mechanisms of the plan in its order, and the shape of each
// variant. It returns all the problems, sorted. A shape with no table is not a problem: its cells are todo.
func Validate(lang string, tables map[string]Table) []string {
	var errs []string
	known := map[string]bool{}
	for _, p := range PlanFor(lang) {
		known[p.Shape] = true
		t, ok := tables[p.Shape]
		if !ok {
			continue
		}
		var names []string
		for _, v := range t.Variants {
			names = append(names, v.Name)
		}
		if !slices.Equal(names, p.Mechanisms) {
			errs = append(errs, fmt.Sprintf("%s: the variants are %v, the plan's are %v", p.Shape, names, p.Mechanisms))
		}
		for _, v := range t.Variants {
			errs = append(errs, validateVariant(lang, p.Shape, v)...)
		}
	}
	for s := range tables {
		if !known[s] {
			errs = append(errs, fmt.Sprintf("%s: no such shape for %s", s, lang))
		}
	}
	sort.Strings(errs)
	return errs
}

// reserved are the names that a gen file may not take: the files the generator writes itself (the hand-written file, the driver, and
// a Rust fixture's manifest), which a gen file of the same name would overwrite.
func reserved(lang string) []string {
	l, ok := langs[lang]
	if !ok {
		return nil
	}
	r := []string{l.file, l.driverFile}
	if lang == "rust" {
		r = append(r, "Cargo.toml", "pm/Cargo.toml")
	}
	return r
}

func validateVariant(lang, shape string, v Variant) []string {
	id := ID(shape, v.Name)
	var errs []string
	bad := func(format string, a ...any) { errs = append(errs, id+": "+fmt.Sprintf(format, a...)) }
	if !nameRE.MatchString(v.Name) {
		bad("the mechanism name is not lower-case letters and digits in words joined by single hyphens")
	}
	if v.NA != "" {
		if len(v.Flow)+len(v.Ctrl)+len(v.Decls)+len(v.Head)+len(v.Gen) > 0 || v.Mark != "" || len(v.ImplicitCalls) > 0 {
			bad("n_a has nothing else")
		}
		return errs
	}
	keyed := slices.Contains(Keyed, shape)
	all := slices.Concat(v.Head, v.Decls, v.Flow, v.Ctrl, []string{v.Mark, v.MarkAfter})
	seen := map[string]bool{}
	for _, g := range v.Gen {
		if n := path.Clean(g.Name); seen[n] {
			bad("two gen files are named %q", g.Name)
		} else if slices.Contains(reserved(lang), n) {
			bad("the gen file %q has the name of a file that the generator writes itself", g.Name)
		} else {
			seen[n] = true
		}
		if g.Name == "" || strings.HasPrefix(g.Name, "/") || strings.Contains(g.Name, "..") {
			bad("the gen file name %q is not a path below the fixture", g.Name)
		}
		for _, l := range append(append([]string{}, g.Head...), g.Lines...) {
			all = append(all, l)
			if endCalls.MatchString(l) || strings.Contains(l, "{SRC}") || strings.Contains(l, "{SINK}") {
				bad("%s has a source or a sink in %q: they stay in the hand-written file", g.Name, l)
			}
		}
	}
	for _, l := range all {
		for _, s := range slotRE.FindAllString(l, -1) {
			switch {
			case !slots[s]:
				bad("the slot %s in %q is unknown", s, l)
			case !keyed && (s == "{KEY}" || s == "{OKEY}"):
				bad("the slot %s in %q is for a keyed shape (%v)", s, l, Keyed)
			}
		}
	}
	for name, body := range map[string][]string{"flow": v.Flow, "ctrl": v.Ctrl} {
		text := strings.Join(body, "\n")
		for _, s := range []string{"{SRC}", "{SINK}"} {
			if n := strings.Count(text, s); n != 1 {
				bad("%s has %d of %s, not 1", name, n, s)
			}
		}
	}
	if len(v.Flow) != len(v.Ctrl) {
		bad("ctrl has %d lines, flow has %d: the control changes one line", len(v.Ctrl), len(v.Flow))
	} else {
		diff := 0
		for i := range v.Flow {
			if v.Flow[i] != v.Ctrl[i] {
				diff++
			}
		}
		if diff != 1 {
			bad("ctrl differs from flow in %d lines, not 1", diff)
		}
	}
	if v.Mark == "" {
		bad("no mark: a row's gen position needs the text of the generated code")
	}
	if v.MarkFile != "" && !slices.ContainsFunc(v.Gen, func(g GenFile) bool { return g.Name == v.MarkFile }) {
		bad("mark_file %q is not a gen file", v.MarkFile)
	}
	return errs
}
