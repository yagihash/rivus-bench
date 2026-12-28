package axes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ctxTable is a table of the shape the set uses: the control reads the other request, which is the one changed line.
const ctxTable = `{"axis":"ctx","variants":[
 {"name":"local","decls":["type req{N} struct{ v {T} }"],
  "flow":["a := req{N}{v: {SRC}}","b := req{N}{v: {K}}","_, _ = a, b","{SINK}(a.v)"],
  "ctrl":["a := req{N}{v: {SRC}}","b := req{N}{v: {K}}","_, _ = a, b","{SINK}(b.v)"]},
 {"name":"call","n_a":"the language has no such thing"}]}`

func writeTable(t *testing.T, root, lang, axis, text string) {
	t.Helper()
	dir := TablesDir(root, lang)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, axis+".json"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// naRest is an n_a entry for each of an axis's variants after the first, so that a test table writes the first one only and follows the
// plan for the others.
func naRest(variants []string) []Variant {
	var out []Variant
	for _, name := range variants[1:] {
		out = append(out, Variant{Name: name, NA: "r"})
	}
	return out
}

// tableText is the text of a table: first, the first variant of the plan as JSON, and naRest of the others.
func tableText(axis, first string, variants []string) string {
	entries := []string{first}
	for _, v := range naRest(variants) {
		b, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		entries = append(entries, string(b))
	}
	return `{"axis":"` + axis + `","variants":[` + strings.Join(entries, ",\n ") + `]}`
}

func TestValidate(t *testing.T) {
	ok := Variant{Name: "local", Flow: []string{"x := {SRC}", "{SINK}(x)"}, Ctrl: []string{"x := {K}", "{SINK}(x)"}}
	cases := []struct {
		name string
		t    Table
		want string
	}{
		{"fine", Table{Axis: "branch", Variants: append([]Variant{{Name: "local", Flow: []string{"x := {SRC}", "{SINK}(x)"}, Ctrl: []string{"x := {SRC}", "{SINK}({K})"}}}, naRest(branchVariants())...)}, ""},
		{"unknown axis", Table{Axis: "nope", Variants: nil}, "nope: no such axis"},
		{"missing variant", Table{Axis: "ctx", Variants: []Variant{ok}}, "the variants are [local]"},
		{"two sources", Table{Axis: "ctx", Variants: []Variant{{Name: "local", Flow: []string{"{SRC} {SRC}", "{SINK}(x)"}, Ctrl: []string{"{SRC} {K}", "{SINK}(x)"}}, {Name: "call", NA: "r"}}}, "flow has 2 of {SRC}"},
		{"two lines changed", Table{Axis: "ctx", Variants: []Variant{{Name: "local", Flow: []string{"a := {SRC}", "{SINK}(a)", "b"}, Ctrl: []string{"a := {K}", "{SINK}({K})", "b"}}, {Name: "call", NA: "r"}}}, "differs from flow in 2 lines"},
		{"unknown slot", Table{Axis: "ctx", Variants: []Variant{{Name: "local", Flow: []string{"{SRC}{X}", "{SINK}"}, Ctrl: []string{"{SRC}{X}", "{SINK}()"}}, {Name: "call", NA: "r"}}}, "the slot {X}"},
		{"n/a with a body", Table{Axis: "ctx", Variants: []Variant{{Name: "local", NA: "r", Flow: []string{"x"}}, {Name: "call", NA: "r"}}}, "n_a has no imports, decls"},
	}
	for _, c := range cases {
		got := strings.Join(Validate("go", map[string]Table{c.t.Axis: c.t}), "\n")
		if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q, got %q", c.name, c.want, got)
		}
	}
}

func TestValidateSlotWithArgument(t *testing.T) {
	for _, c := range []struct {
		lang, slot string
		ok         bool
	}{
		{"dart", "{PARSE:s}", true},
		{"rust", "{PARSE:s}", true},
		{"go", "{PARSE:s}", false},
		{"dart", "{PARSE:S}", false},
		{"rust", "{PARSR:s}", false},
		{"dart", "{PARSE}", false},
	} {
		v := Variant{Name: "local", Flow: []string{"a := {SRC}", "{SINK}(" + c.slot + ")"}, Ctrl: []string{"a := {SRC}{K}", "{SINK}(" + c.slot + ")"}}
		errs := validateVariant(c.lang, "ctx", v)
		if rejected := strings.Contains(strings.Join(errs, "\n"), "the slot "+c.slot); rejected == c.ok {
			t.Errorf("%s %s: %v", c.lang, c.slot, errs)
		}
	}
}

func TestGenerateGo(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "go", "ctx", ctxTable)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	fx := string(files["axes/go/fixtures/ctx--local/fixture.go"])
	for _, want := range []string{
		"func flow_int()", "func ctrl_int()", "func flow_string()", "func ctrl_string()",
		"a := reqInt{v: source()}", "sinkString(b.v)", `b := reqString{v: "c20"}`, `"ctrl_string": ctrl_string,`, `rt.P("fixture.go:`,
	} {
		if !strings.Contains(fx, want) {
			t.Errorf("fixture.go lacks %q:\n%s", want, fx)
		}
	}
	if _, ok := files["axes/go/fixtures/ctx--call/fixture.go"]; ok {
		t.Error("an n_a variant has a fixture")
	}
	if !strings.Contains(string(files["axes/go/fixtures/ctx--local/main.go"]), "rt.RunFlows(flowVariants, ss)") {
		t.Error("no driver")
	}
}

// Writing twice settles in the same state, and a fixture that no table makes any more is removed.
func TestWriteIsIdempotentAndRemovesStale(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "go", "ctx", ctxTable)
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	stale := filepath.Join(root, "axes", "go", "fixtures", "old--one")
	if err := os.MkdirAll(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := Write(root, "go", files); err != nil {
			t.Fatal(err)
		}
		if errs := CheckTree(root, "go"); len(errs) > 0 {
			t.Fatalf("pass %d: %v", i, errs)
		}
	}
	if _, err := os.Stat(stale); err == nil {
		t.Error("the stale fixture stays")
	}
	if err := os.WriteFile(filepath.Join(root, "axes/go/fixtures/ctx--local/fixture.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if errs := CheckTree(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "is not what") {
		t.Errorf("a hand edit is not seen: %v", errs)
	}
}

func TestNoTableNoFixtures(t *testing.T) {
	root := t.TempDir()
	files, errs := Generate(root, "go")
	if len(files) != 0 || len(errs) != 0 {
		t.Fatal(files, errs)
	}
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "axes")); err == nil {
		t.Error("axes/ was made")
	}
	if _, errs := Generate(root, "perl"); len(errs) != 1 {
		t.Errorf("a language with no generator: %v", errs)
	}
}

func TestNameRE(t *testing.T) {
	for name, ok := range map[string]bool{"local": true, "fld-2": true, "elem-field-cap-field": true, "a--b": false, "a-": false, "-a": false, "2a": false, "A": false, "": false} {
		if nameRE.MatchString(name) != ok {
			t.Errorf("%q: want %v", name, ok)
		}
	}
}

func TestValidateRejectsAxisOfAnotherLanguage(t *testing.T) {
	old := Plan
	defer func() { Plan = old }()
	Plan = []PlanAxis{{Axis: "ctx", Variants: []string{"local"}, Langs: []string{"go"}}}
	tb := map[string]Table{"ctx": {Axis: "ctx", Variants: []Variant{{Name: "local", NA: "r"}}}}
	if errs := Validate("go", tb); len(errs) != 0 {
		t.Errorf("go has the axis: %v", errs)
	}
	if errs := Validate("dart", tb); len(errs) != 1 || !strings.Contains(errs[0], "no such axis for dart") {
		t.Errorf("dart has no such axis: %v", errs)
	}
	if got := Fixtures("dart", tb); len(got) != 0 {
		t.Errorf("fixtures of an axis the language lacks: %v", got)
	}
}
