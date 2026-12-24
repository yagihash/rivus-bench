package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

const head = "package main\n\nimport rt \"x/rt\"\n\n"

func TestID(t *testing.T) {
	cases := []struct{ kind, variant, want string }{
		{"IfStmt", "-", "ifstmt"},
		{"ForStmt", "three-clause", "forstmt--three-clause"},
		{"RangeStmt", "Map Key/x", "rangestmt--map-key-x"},
	}
	for _, c := range cases {
		if got := ID(table.Row{Kind: c.kind, Variant: c.variant}); got != c.want {
			t.Errorf("ID(%s,%s)=%q, want %q", c.kind, c.variant, got, c.want)
		}
	}
}

func TestInsertProbesKeepsPositions(t *testing.T) {
	src := head + "type T struct{}\n\nfunc (t *T) M() {\n\trt.T(1)\n}\n\nfunc fixture() {\n\tvar t T\n\tt.M()\n}\n"
	out, errs := InsertProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	a, b := strings.Split(src, "\n"), strings.Split(string(out), "\n")
	if len(a) != len(b) {
		t.Fatalf("line count %d -> %d", len(a), len(b))
	}
	probes := 0
	for i := range a {
		if !strings.HasPrefix(b[i], a[i]) { // only text appended after the brace
			t.Errorf("line %d moved: %q -> %q", i+1, a[i], b[i])
		}
		if b[i] != a[i] {
			probes++
		}
	}
	if probes != 2 {
		t.Errorf("%d probes, want 2", probes)
	}
	for _, w := range []string{`rt.P("fixture.go:7:13 T.M")`, `rt.P("fixture.go:11:6 fixture")`} {
		if !strings.Contains(string(out), w) {
			t.Errorf("missing %s in\n%s", w, out)
		}
	}
}

func TestInsertProbesBraceMustEndLine(t *testing.T) {
	_, errs := InsertProbes([]byte(head + "func fixture() { rt.T(1) }\n"))
	if len(errs) != 1 || !strings.Contains(errs[0], "must end its line") {
		t.Fatalf("%v", errs)
	}
}

func TestCheckDLimit(t *testing.T) {
	ok := head + "func fixture() {\n\tfor n := 0; n < 2 && rt.D(); n++ {\n\t}\n\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n}\n" // 2+1+1+1 = 5
	if errs := Check([]byte(ok)); len(errs) != 0 {
		t.Fatalf("%v", errs)
	}
	bad := strings.Replace(ok, "\tif rt.D() {\n\t}\n", "\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n", -1) // 8
	if errs := Check([]byte(bad)); len(errs) != 1 || !strings.Contains(errs[0], "8 rt.D() calls") {
		t.Fatalf("%v", errs)
	}
	nested := head + "func fixture() {\n\tfor n := 0; n < 2; n++ {\n\t\tfor m := 0; m < 2 && rt.D(); m++ {\n\t\t}\n\t}\n}\n" // 4
	if errs := Check([]byte(nested)); len(errs) != 0 {
		t.Fatalf("%v", errs)
	}
}

func TestCheckDThroughHelpers(t *testing.T) {
	helper := "func h() bool {\n\treturn rt.D()\n}\n\n"
	twice := head + helper + "func fixture() {\n\tif h() {\n\t}\n\tif h() {\n\t}\n}\n" // 2
	if errs := Check([]byte(twice)); len(errs) != 0 {
		t.Fatalf("%v", errs)
	}
	four := head + helper + "func fixture() {\n\tfor n := 0; n < 2; n++ {\n\t\tif h() {\n\t\t}\n\t\tif h() {\n\t\t}\n\t}\n}\n" // 4
	if errs := Check([]byte(four)); len(errs) != 0 {
		t.Fatalf("%v", errs)
	}
	bad := head + helper + "func fixture() {\n\tfor n := 0; n < 2; n++ {\n\t\tif h() {\n\t\t}\n\t\tif h() {\n\t\t}\n\t\tif h() {\n\t\t}\n\t\tif h() {\n\t\t}\n\t}\n}\n" // 8
	if errs := Check([]byte(bad)); len(errs) != 1 || !strings.Contains(errs[0], "8 rt.D() calls") {
		t.Fatalf("%v", errs)
	}
}

func TestCheckDRecursion(t *testing.T) {
	src := head + "func a() bool {\n\treturn b() && rt.D()\n}\n\nfunc b() bool {\n\treturn a()\n}\n\nfunc fixture() {\n\tif a() {\n\t}\n}\n"
	errs := Check([]byte(src))
	if len(errs) == 0 || !strings.Contains(errs[0], "recursion") {
		t.Fatalf("%v", errs)
	}
}

func TestCheckOneCallPerLine(t *testing.T) {
	src := head + "func f() int { return 1 }\n\nfunc fixture() {\n\trt.T(1); rt.T(2)\n\t_ = f() + f()\n\t_ = f()\n\tif rt.D() {\n\t}\n}\n"
	errs := Check([]byte(src))
	if len(errs) != 1 || !strings.HasPrefix(errs[0], "fixture.go:9:") {
		t.Fatalf("%v", errs)
	}
}

func TestRenderParseError(t *testing.T) {
	if _, err := Render("x.tmpl", "{{if}}", table.Row{}); err == nil {
		t.Fatal("want an error")
	}
}

func TestInsertProbesClosuresAndRangeFunc(t *testing.T) {
	src := head + `func seq(yield func(int) bool) {
	yield(1)
}

func fixture() {
	defer func() {
		func() {
			rt.T(1)
		}()
	}()
	for range seq {
		rt.T(2)
	}
	for range 2 {
		rt.T(3)
	}
}
`
	out, errs := InsertProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, w := range []string{
		`rt.P("fixture.go:9:6 fixture")`, `rt.P("fixture.go:10:8 func-lit")`,
		`rt.P("fixture.go:11:3 func-lit")`, `rt.PB("fixture.go:15:2 range-body")`,
	} {
		if !strings.Contains(string(out), w) {
			t.Errorf("missing %s in\n%s", w, out)
		}
	}
	if strings.Contains(string(out), "defer rt.P(") {
		t.Error("the committed form holds the deferred exit hook, which only take-truth adds")
	}
	if n := strings.Count(string(out), "rt.P("); n != 4 { // seq, fixture, 2 literals; the range body has rt.PB, the second range none
		t.Errorf("%d probes, want 4", n)
	}
	if u := Unprobed(out); len(u) != 0 {
		t.Errorf("unprobed after InsertProbes: %v", u)
	}
	if u := Unprobed([]byte(src)); len(u) != 5 {
		t.Errorf("Unprobed on the bare source = %v, want 5 entries", u)
	}
}

func TestRangeUnknownTypeIsAnError(t *testing.T) {
	_, errs := InsertProbes([]byte(head + "func fixture() {\n\tfor range other.Seq() {\n\t}\n}\n"))
	if len(errs) != 1 || !strings.Contains(errs[0], "type of the range expression is unknown") {
		t.Fatalf("%v", errs)
	}
}

// The type of a range expression may be declared in another package of the program (Module): the body of an iterator function of one
// is probed, that of a slice or a map is not, and Unprobed answers the same.
func TestRangeTypesOfAnotherPackage(t *testing.T) {
	m := NewModule(map[string][][]byte{
		"x/model": {[]byte("package model\n\ntype List []int\n\ntype Index map[string]int\n")},
		"x/query": {
			[]byte("package query\n\nimport (\n\t\"iter\"\n\t\"x/model\"\n)\n\nfunc All() iter.Seq[model.Index] {\n\treturn nil\n}\n"),
			[]byte("package query\n\nimport \"x/model\"\n\nfunc List() model.List {\n\treturn nil\n}\n\nfunc Index() model.Index {\n\treturn nil\n}\n"),
		},
	})
	src := []byte(`package main

import (
	"x/model"
	"x/query"
)

func fixture(p model.List) {
	for range p {
	}
	for range query.List() {
	}
	for range query.Index() {
	}
	for range query.All() {
	}
}
`)
	out, errs := m.InsertProbesIn("a.go", src)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if n := strings.Count(string(out), "rt.PB("); n != 1 || !strings.Contains(string(out), `rt.PB("a.go:15:2 range-body")`) {
		t.Errorf("want only the loop over the iterator probed:\n%s", out)
	}
	if u := m.Unprobed("a.go", out); len(u) != 0 {
		t.Errorf("unprobed: %v", u)
	}
	if u := m.Unprobed("a.go", src); len(u) != 2 { // fixture and the iterator's body
		t.Errorf("Unprobed on the bare source = %v, want 2 entries", u)
	}
	// a type that no package declares, or of a package that is not of the program, is still unknown
	for _, expr := range []string{"query.Missing()", "other.Seq()"} {
		_, errs := m.InsertProbesIn("a.go", []byte("package main\n\nimport (\n\t\"x/other\"\n\t\"x/query\"\n)\n\nfunc fixture() {\n\tfor range "+expr+" {\n\t}\n}\n"))
		if len(errs) != 1 || !strings.Contains(errs[0], "type of the range expression is unknown") {
			t.Errorf("%s: %v", expr, errs)
		}
	}
}

// Every function in the committed Go fixtures has a probe: nothing is silently left out.
func TestCommittedFixturesAreFullyProbed(t *testing.T) {
	files, _ := filepath.Glob("../../fixtures/go/*/fixture.go")
	more, _ := filepath.Glob("../../fixtures/go/*/*/*.go") // the packages of its own (splitFiles)
	files = append(files, more...)
	if len(files) == 0 {
		t.Fatal("no committed Go fixtures found")
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if u := Unprobed(src); len(u) > 0 {
			t.Errorf("%s: %v", f, u)
		}
	}
}

// No committed Go fixture holds rt.S or rt.G: harness/wrap adds them at take-truth time (§2.4).
func TestCommittedGoFixturesAreWrapperFree(t *testing.T) {
	files, _ := filepath.Glob("../../fixtures/go/*/fixture.go")
	more, _ := filepath.Glob("../../fixtures/go/*/*/*.go")
	files = append(files, more...)
	if len(files) == 0 {
		t.Fatal("no committed Go fixtures found")
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range []string{"rt.S(", "rt.G("} {
			if strings.Contains(string(src), m) {
				t.Errorf("%s holds %s", f, m)
			}
		}
	}
}

// The generator writes no rt.S and no rt.G: harness/wrap adds them to the copy take-truth runs.
func TestInsertProbesWritesNoDeferOrGoMarker(t *testing.T) {
	src := head + "func g() {\n}\n\nfunc fixture() {\n\tdefer g()\n\tgo g()\n\tgo func() {\n\t}()\n}\n"
	out, errs := InsertProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if strings.Contains(string(out), "rt.S(") || strings.Contains(string(out), "rt.G(") {
		t.Errorf("want no marker of the runtime:\n%s", out)
	}
	if line := strings.Split(string(out), "\n")[10]; !strings.Contains(line, "fixture.go:11:5 func-lit") {
		t.Errorf("the probe id is the column of the committed line: %q", line)
	}
	if errs := Check(out); len(errs) != 0 {
		t.Errorf("a call is counted on the line: %v", errs)
	}
}

func TestSplitFilesAndPackageOfItsOwn(t *testing.T) {
	text := head + "func fixture() {\n}\n\n//file: dep/dep.go\npackage dep\n\nfunc init() {\n}\n"
	files, problems := build("go", []byte(text), nil)
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	if got := string(files["dep/dep.go"]); !strings.Contains(got, `func init() {rt.P("dep/dep.go:3:6 init")`) {
		t.Errorf("dep.go has no probe with its own path in the id:\n%s", got)
	}
	if strings.Contains(string(files["fixture.go"]), "package dep") {
		t.Errorf("fixture.go holds the other package:\n%s", files["fixture.go"])
	}
	// no marks outside fixture.go: the line of a mark is taken to be a line of fixture.go
	_, problems = build("go", []byte(text+"\nfunc f() {\n\trt.T(1)\n}\n"), nil)
	if len(problems) == 0 || !strings.Contains(problems[0], "cannot call rt.T") {
		t.Errorf("a mark in a package of its own: %v", problems)
	}
	// an extra file that does not parse reports the parse error, not the rt.T message
	_, problems = build("go", []byte(text+"\nfunc f( {\n"), nil)
	if len(problems) == 0 || strings.Contains(strings.Join(problems, "\n"), "cannot call rt.T") {
		t.Errorf("a syntax error in a package of its own: %v", problems)
	}
	for _, bad := range []string{"//file: ../x.go\npackage x\n", "//file: \npackage x\n"} {
		if _, _, err := splitFiles([]byte(head + "\n" + bad)); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}

// A range over a function of the standard library (iter.Seq results) is a range-over-func
// loop like one over the fixture's own iterator: its body is probed with rt.PB.
func TestRangeStdIterators(t *testing.T) {
	src := `package main

import (
	"maps"
	"slices"
	rt "x/rt"
)

func fixture() {
	for range slices.Values([]int{1}) {
		rt.T(1)
	}
	for range maps.Keys(map[int]int{1: 1}) {
		rt.T(2)
	}
	for range []int{1} {
		rt.T(3)
	}
}
`
	out, errs := InsertProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if n := strings.Count(string(out), "rt.PB("); n != 2 {
		t.Errorf("%d range bodies probed, want 2 (the slice loop is not one):\n%s", n, out)
	}
	if u := Unprobed(out); len(u) != 0 {
		t.Errorf("unprobed: %v", u)
	}
}

func TestGoVariants(t *testing.T) {
	m := table.Meaning{Slots: []string{"A", "COND", "U", "SINK"}, Control: "U", Body: []string{"x := {A}", "if {COND} > 0 {", "\tx = 1", "}", "{SINK}(x)"},
		Flows: []table.Flow{{ID: "a-b", From: "A", To: "SINK", Via: "assign"}}}
	vs := VariantsOf("go", m)
	if len(vs) != 2 || vs[0] != "func flow_a_b() {\n\tx := source()\n\tif 20 > 0 {\n\t\tx = 1\n\t}\n\tsink(x)\n}\n" || !strings.HasPrefix(vs[1], "func ctrl_1() {") ||
		variantName(vs[0]) != "flow_a_b" || variantName(vs[1]) != "ctrl_1" {
		t.Errorf("variants: %q", vs)
	}
	files, errs := build("go", []byte(head+"func fixture() {\n\trt.T(1)\n}\n"), vs)
	if len(errs) != 0 {
		t.Fatalf("build: %v", errs)
	}
	fx, drv := string(files["fixture.go"]), string(files["main.go"])
	for _, w := range []string{FlowMarker, `rt.P("fixture.go:`, "func flow_a_b() {rt.P(", `"ctrl_1": ctrl_1,`} {
		if !strings.Contains(fx, w) {
			t.Errorf("fixture lacks %q:\n%s", w, fx)
		}
	}
	if !strings.Contains(drv, "rt.RunFlows(flowVariants, ss)") {
		t.Error("the driver does not reach the variants")
	}
	if d, tt, _ := Count(files["fixture.go"]); d != 0 || tt != 1 {
		t.Errorf("Count past the marker: %d d, %d t", d, tt)
	}
	// more than MaxDVariant d() sites in one variant is an error; a fixture without variants has no map
	_, errs = build("go", []byte(head+"func fixture() {\n\trt.T(1)\n}\n"), []string{"func flow_x() {\n\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n}\n"})
	if len(errs) != 1 || !strings.Contains(errs[0], "flow_x: 4 rt.D() calls in the variant") {
		t.Errorf("errors: %v", errs)
	}
	files, _ = build("go", []byte(head+"func fixture() {\n\trt.T(1)\n}\n"), nil)
	if strings.Contains(string(files["fixture.go"]), "flowVariants") || !strings.Contains(string(files["main.go"]), "rt.RunFlows(nil, ss)") {
		t.Error("a fixture without variants must not reach for them")
	}
}

func TestResolveRtUse(t *testing.T) {
	m := rtUseMarker
	for _, c := range []struct{ name, in, want string }{
		{"no marker", "use rt::{d, p, t};\nd();\n", "use rt::{d, p, t};\nd();\n"},
		{"without d", "use rt::" + m + ";\np();\n", "use rt::{p, t};\np();\n"},
		{"with d", "use rt::" + m + ";\nd();\n", "use rt::{d, p, t};\nd();\n"},
		{"d in comment", "use rt::" + m + ";\n// d()\n", "use rt::{p, t};\n// d()\n"},
	} {
		if got := string(resolveRtUse([]byte(c.in))); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCallsD(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      bool
	}{
		{"call", "fn main() { d(); }", true},
		{"call after comment", "// d()\nd();", true},
		{"line comment", "p(); // d()\n", false},
		{"block comment", "p(); /* d() */", false},
		{"nested block comment", "/* a /* d() */ d() */ p();", false},
		{"method call", "x.d();", false},
		{"method call after space", "x\n  .d();", false},
		{"method and call", "x.d(); d();", true},
		{"longer name", "end(); odd();", false},
		{"by name (known limit)", "f(d);", false},
		{"// in a string", `p("//"); d();`, true},
		{"/* in a string", `p("/*"); d();`, true},
		{"d() in a string", `p("d()");`, false},
		{"escaped quote", `p("\" // "); d();`, true},
		{"raw string", `p(r#"// "x" /*"#); d();`, true},
		{"d() in a raw string", `p(r##"d() "# d()"##);`, false},
		{"// in a char", `let c = '/'; p("//", '"'); d();`, true},
		{"escaped char", `p('\''); p("/*"); d();`, true},
		{"lifetime", `fn f<'a>(x: &'a str) { d(); }`, true},
		{"byte string", `p(b"//"); d();`, true},
		{"raw byte string, backslash before the quote", `p(br"\\"); d();`, true},
		{"raw C string, backslash before the quote", `p(cr"\\"); d();`, true},
		{"d() in a raw byte string", `p(br#"d() \"#);`, false},
		{"ident ending in br", `abr"x"; d();`, true},
		{"ident ending in r", `bar#"x"; d();`, true},
	} {
		if got := callsD([]byte(c.src)); got != c.want {
			t.Errorf("%s: callsD(%q) = %v, want %v", c.name, c.src, got, c.want)
		}
	}
}
