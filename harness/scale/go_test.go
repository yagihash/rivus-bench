package scale

import (
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func goProgram(t *testing.T, n, perFile int, typ string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "go", Shape: "callsites", N: n, PerFile: perFile, Types: typ, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func text(p Program, name string) string {
	for _, s := range p.Sources {
		if s.Name == name {
			return string(s.Text)
		}
	}
	return "<missing " + name + ">"
}

func TestGoCallsitesText(t *testing.T) {
	p := goProgram(t, 3, 250, "int")
	want := "package main\n\nfunc u0() {\n\tsink(0, id(source(0)))\n}\n\nfunc u1() {\n\tsink(1, id(source(1)))\n}\n\nfunc u2() {\n\tsink(2, id(source(2)))\n}\n"
	if got := text(p, "u0000.go"); got != want {
		t.Errorf("u0000.go:\n%s", got)
	}
	run := text(p, "run.go")
	for _, s := range []string{"func id(x int) int { return x }", "func run_int() {\n\tu0()\n\tu1()\n\tu2()\n}", `{"int", 3, run_int},`} {
		if !strings.Contains(run, s) {
			t.Errorf("run.go lacks %q:\n%s", s, run)
		}
	}
	if got := text(p, "go.mod"); got != "module scalebench\n\ngo 1.27\n" {
		t.Errorf("go.mod %q", got)
	}
	s := goProgram(t, 3, 250, "string")
	if got := text(s, "u0000.go"); !strings.Contains(got, "func s_u1() {\n\tsinkString(1, s_id(sourceString(1)))\n}") {
		t.Errorf("string lane:\n%s", got)
	}
}

func TestGoSplitter(t *testing.T) {
	p := goProgram(t, 12, 5, "int")
	var names []string
	for _, s := range p.Sources {
		names = append(names, s.Name)
	}
	if got, want := strings.Join(names, " "), "bench.go go.mod run.go u0000.go u0001.go u0002.go"; got != want {
		t.Errorf("files %s, want %s", got, want)
	}
	if !strings.Contains(text(p, "u0001.go"), "func u5() {") || strings.Contains(text(p, "u0001.go"), "func u4()") ||
		!strings.Contains(text(p, "u0002.go"), "func u11() {") {
		t.Error("units are not split 5 per file")
	}
	// some row has its source in another file than its sink (the sources are in run.go, the sinks in the unit files)
	var cross bool
	for _, f := range p.Flows {
		a, b, _ := strings.Cut(f.Source, ":")
		if c, _, _ := strings.Cut(f.Sink, ":"); a != c && b != "" {
			cross = true
		}
	}
	if !cross {
		t.Error("no row crosses files")
	}
}

func TestGoLanes(t *testing.T) {
	if got := GoInt.Step("x", "3"); got != "x + 3" {
		t.Error(got)
	}
	if got := GoString.Step("x", "3"); got != `x + "3"` {
		t.Error(got)
	}
	if GoInt.Cond("x") != "x >= 0" || GoString.Cond("x") != "len(x) > 5" || GoString.Prefix != "s_" {
		t.Error("lane values")
	}
}

func TestGoCanonicalAndPositions(t *testing.T) {
	for _, typ := range []string{"int", "string", "both"} {
		p := goProgram(t, 12, 5, typ)
		files := map[string]string{}
		for _, s := range p.Sources {
			files[s.Name] = string(s.Text)
			if strings.HasSuffix(s.Name, ".go") {
				if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
					t.Errorf("%s (%s) is not in gofmt form: %v", s.Name, typ, err)
				}
			}
		}
		for _, f := range p.Flows {
			checkAt(t, files, f.Source, map[string]string{"int": "source(", "string": "sourceString("}[f.Type])
			checkAt(t, files, f.Sink, map[string]string{"int": "sink(", "string": "sinkString("}[f.Type])
		}
	}
}

// checkAt checks that file:line:col points at tok.
func checkAt(t *testing.T, files map[string]string, at, tok string) {
	t.Helper()
	p := strings.Split(at, ":")
	if len(p) != 3 {
		t.Fatalf("position %q", at)
	}
	var line, col int
	if _, err := fmt.Sscan(p[1], &line); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Sscan(p[2], &col); err != nil {
		t.Fatal(err)
	}
	l := strings.Split(files[p[0]], "\n")
	if line < 1 || line > len(l) || col < 1 || !strings.HasPrefix(l[line-1][col-1:], tok) {
		t.Errorf("%s does not point at %s", at, tok)
	}
}

func needGo(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH (CI has it)")
	}
}

func TestCheckGoCommitted(t *testing.T) {
	needGo(t)
	root := repoRoot(t)
	n := 0
	for _, tg := range Committed(root) {
		if tg.Opts.Lang != "go" {
			continue
		}
		n++
		if err := CheckDir(filepath.Join(root, tg.Dir)); err != nil {
			t.Errorf("%s: %v", tg.Dir, err)
		}
		p, err := Generate(tg.Opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range p.Files() {
			b, err := os.ReadFile(filepath.Join(root, tg.Dir, f.Name))
			if err != nil || string(b) != string(f.Text) {
				t.Errorf("%s/%s is not what gen-scale -committed writes", tg.Dir, f.Name)
			}
		}
	}
	if n < 2 {
		t.Errorf("%d committed Go programs", n)
	}
}

// A truth that is wrong must fail the check: a dropped positive row, and a row whose sink is changed by another source.
func TestCheckGoCatchesWrongTruth(t *testing.T) {
	needGo(t)
	p := goProgram(t, 3, 250, "int")
	rows := p.Flows[:0:0]
	for _, f := range p.Flows {
		if f.ID != "int-1-1" {
			rows = append(rows, f)
		}
	}
	p.Flows = rows
	dir := t.TempDir()
	if err := WriteDir(dir, p); err != nil {
		t.Fatal(err)
	}
	err := CheckDir(dir)
	if err == nil || !strings.Contains(err.Error(), "source 1 changes sink 1") {
		t.Errorf("a missing positive row passed the check: %v", err)
	}
}

// TestGoDispatchText is the sketch at N = 3, the int lane; at N = 12 with -per-file 5 the interface stays in the first
// file and the control rows cross files.
func TestGoDispatchText(t *testing.T) {
	gen := func(o Options) Program {
		o.Lang, o.Shape, o.Root = "go", "dispatch", repoRoot(t)
		p, err := GenerateChecked(o)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := gen(Options{N: 3, Types: "int"})
	u := text(p, "u0000.go")
	for _, s := range []string{"type Op interface{ apply(x int) int }", "type A1 struct{ c int }\n\nfunc (a A1) apply(x int) int { return x + a.c }", "func u2() {\n\tvar o Op = A2{c: 12}\n\tsink(2, o.apply(source(2)))\n}"} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.go lacks %q:\n%s", s, u)
		}
	}
	if r := p.Flows[0]; r.ID != "int-0-0" || p.Meta.Counts.Types != 4 || p.Meta.Counts.Functions != 3 {
		t.Errorf("row %+v counts %+v", r, p.Meta.Counts)
	}
	p = gen(Options{N: 12, PerFile: 5})
	u = text(p, "u0002.go")
	if !strings.Contains(u, "type s_A11 struct{ c string }") || strings.Contains(u, "interface") {
		t.Errorf("u0002.go:\n%s", u)
	}
	if !strings.Contains(text(p, "u0000.go"), `var o s_Op = s_A0{c: "10"}`) {
		t.Error("string lane")
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-11" && (r.Flow || !strings.HasPrefix(r.Source, "u0000.go:") || !strings.HasPrefix(r.Sink, "u0002.go:")) {
			t.Errorf("control %+v", r)
		}
	}
}

func goGen(t *testing.T, shape string, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", shape, repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoNestText is the sketch at N = 3, int lane; at N = 12 with -per-file 5 the types are split over three files and
// build.go (which holds every source and sink) is another file than the types.
func TestGoNestText(t *testing.T) {
	p := goGen(t, "nest", Options{N: 3, Types: "int"})
	if got, want := text(p, "u0000.go"), "package main\n\ntype T0 struct{ v int }\n\ntype T1 struct {\n\tinner *T0\n\tv int\n}\n\ntype T2 struct {\n\tinner *T1\n\tv int\n}\n\ntype T3 struct {\n\tinner *T2\n\tv int\n}\n"; got != want {
		t.Errorf("u0000.go:\n%s", got)
	}
	want := "func build() *T3 {\n\tt0 := &T0{v: source(0)}\n\tt1 := &T1{inner: t0, v: source(1)}\n\tt2 := &T2{inner: t1, v: source(2)}\n\treturn &T3{inner: t2, v: source(3)}\n}\n\n" +
		"func read(t3 *T3) {\n\td2 := t3.inner\n\td1 := d2.inner\n\td0 := d1.inner\n\tsink(3, t3.v)\n\tsink(2, d2.v)\n\tsink(1, d1.v)\n\tsink(0, d0.v)\n}\n"
	if got := text(p, "build.go"); !strings.Contains(got, want) {
		t.Errorf("build.go:\n%s", got)
	}
	if !strings.Contains(text(p, "run.go"), "func run_int() {\n\tread(build())\n}") || p.Meta.Counts.Types != 4 || p.Meta.Counts.Sinks != 4 {
		t.Errorf("run.go or counts %+v", p.Meta.Counts)
	}
	p = goGen(t, "nest", Options{N: 12, PerFile: 5})
	if u := text(p, "u0002.go"); !strings.Contains(u, "type T12 struct") || !strings.Contains(u, "type s_T10 struct") || strings.Contains(u, "T9 ") {
		t.Errorf("u0002.go:\n%s", u)
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-1" && (r.Flow || !strings.HasPrefix(r.Source, "build.go:") || !strings.HasPrefix(r.Sink, "build.go:")) {
			t.Errorf("control %+v", r)
		}
	}
}

// TestGoClosureText is the sketch at N = 3, int lane (gofmt puts the closure on its own line); at N = 12 with
// -per-file 5 the helper is in run.go, so every unit calls across files.
func TestGoClosureText(t *testing.T) {
	p := goGen(t, "closure", Options{N: 3, Types: "int"})
	if got := text(p, "u0000.go"); !strings.Contains(got, "func u1() {\n\tk := source(1)\n\tf := func(x int) int { return x + k }\n\tsink(1, apply(f, 1))\n}") {
		t.Errorf("u0000.go:\n%s", got)
	}
	if !strings.Contains(text(p, "run.go"), "func apply(f func(int) int, x int) int { return f(x) }") || p.Meta.Counts.Functions != 4 {
		t.Errorf("run.go or counts %+v", p.Meta.Counts)
	}
	p = goGen(t, "closure", Options{N: 12, PerFile: 5})
	if !strings.Contains(text(p, "u0000.go"), `func s_u4() {`+"\n\tk := sourceString(4)\n\tf := func(x string) string { return x + k }\n\tsinkString(4, s_apply(f, \"a\"))") {
		t.Error("string lane")
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-11" && (r.Flow || !strings.HasPrefix(r.Source, "u0000.go:") || !strings.HasPrefix(r.Sink, "u0002.go:")) {
			t.Errorf("control %+v", r)
		}
	}
}

// The new shapes pass the run check at N = 3 and N = 12 (CI runs it on the committed programs too).
func TestCheckGoNestClosure(t *testing.T) {
	needGo(t)
	for _, shape := range []string{"nest", "closure"} {
		for _, n := range []int{3, 12} {
			dir := t.TempDir()
			if err := WriteDir(dir, goGen(t, shape, Options{N: n, PerFile: 5})); err != nil {
				t.Fatal(err)
			}
			if err := CheckDir(dir); err != nil {
				t.Errorf("%s n=%d: %v", shape, n, err)
			}
		}
	}
}
