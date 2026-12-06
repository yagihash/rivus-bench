package scale

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriterPositions(t *testing.T) {
	w := &Writer{Indent: "\t"}
	w.Line("func f() {")
	w.Open()
	p := w.LineMark("sink(1, source(0))", "source(")
	var q Pos
	w.Tok("a := ")
	q = w.Tok("sink(")
	w.Tok("x)")
	w.End()
	w.Close()
	w.Line("}")
	if p != (Pos{2, 10}) { // one tab, then "sink(1, " is 8 bytes
		t.Errorf("LineMark = %v", p)
	}
	if q != (Pos{3, 7}) {
		t.Errorf("Tok = %v", q)
	}
	if got, want := string(w.Bytes()), "func f() {\n\tsink(1, source(0))\n\ta := sink(x)\n}\n"; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
	if w.Lines() != 4 || q.At("u0000.go") != "u0000.go:3:7" {
		t.Errorf("lines %d, at %s", w.Lines(), q.At("u0000.go"))
	}
}

func TestGolden(t *testing.T) {
	rows := []Flow{
		{Fixture: "chain-n3", Flow: true, Func: "c1", ID: "int-0-1", Sink: "u0000.go:2:25", Source: "run.go:2:27", Type: "int"},
		{Fixture: "chain-n3", Func: "c1", ID: "int-1-1", Implicit: true, Sink: "u0000.go:2:25", Source: "run.go:2:41", Type: "int"},
	}
	want := `{"fixture":"chain-n3","flow":true,"func":"c1","id":"int-0-1","implicit":false,"sink":"u0000.go:2:25","source":"run.go:2:27","type":"int"}
{"fixture":"chain-n3","flow":false,"func":"c1","id":"int-1-1","implicit":true,"sink":"u0000.go:2:25","source":"run.go:2:41","type":"int"}
`
	if got := string(FlowJSONL(rows)); got != want {
		t.Errorf("flow.jsonl:\n%s\nwant\n%s", got, want)
	}
	m := Meta{Complete: true, Counts: Counts{Files: 3, Functions: 4, Lines: 20, Rows: 2, Sinks: 5, Sources: 2}, FlowSources: []int{-1, 6},
		Lang: "go", LangVersion: "go1.27", N: 3, PerFile: 250, Schema: 1, Shape: "chain", Toolchain: "go1.27.4", Types: []string{"int", "string"}}
	want = `{"complete":true,"counts":{"files":3,"functions":4,"lines":20,"rows":2,"sinks":5,"sources":2,"types":0},"flow_sources":[-1,6],"lang":"go","lang_version":"go1.27","n":3,"per_file":250,"schema":1,"shape":"chain","toolchain":"go1.27.4","types":["int","string"]}
`
	if got := string(MetaJSON(m)); got != want {
		t.Errorf("meta.json:\n%s\nwant\n%s", got, want)
	}
}

func TestValidate(t *testing.T) {
	ok := Options{Lang: "go", Shape: "chain", N: 3}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"unknown shape", func(o *Options) { o.Shape = "zigzag" }, "unknown shape"},
		{"unknown lang", func(o *Options) { o.Lang = "c" }, "unknown lang"},
		{"n below 3", func(o *Options) { o.N = 2 }, "-n 2"},
		{"n above max", func(o *Options) { o.N = MaxN + 1 }, "-n"},
		{"type", func(o *Options) { o.Types = "float" }, "-type"},
		{"scc pkgs", func(o *Options) { o.Shape = "scc"; o.Pkgs = 2 }, "cycle"},
		{"nest pkgs", func(o *Options) { o.Shape = "nest"; o.Pkgs = 2 }, "only chain and dispatch"},
		{"pkgs above n", func(o *Options) { o.Pkgs = 4 }, "above -n"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	if err := ok.Validate(); err != nil {
		t.Error(err)
	}
}

// fake registers a language with one shape for the test and removes it afterwards.
func fake(t *testing.T, pkgs bool) {
	t.Helper()
	RegisterLang("go", func(dir string, m Meta) error { return nil })
	RegisterShape("go", "chain", func(o Options) (Program, error) {
		return Program{Sources: []Source{{"u0000.go", []byte("package main\n")}, {"bench.go", []byte("package main\n\n")}},
			Flows: []Flow{{Flow: false, ID: "int-1-0", SrcID: 1, Type: "int"}, {Flow: true, ID: "int-0-0", Type: "int"}}}, nil
	})
	if pkgs {
		RegisterPkgs("go", "chain")
	}
	t.Cleanup(func() {
		delete(langs, "go")
		delete(renderers, key{"go", "chain"})
		delete(pkgsShapes, key{"go", "chain"})
	})
}

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..")
}

// committedOf is Committed of one language: the real languages register themselves in init, the test's fake one is "go".
func committedOf(root, lang string) []Target {
	var ts []Target
	for _, tg := range Committed(root) {
		if tg.Opts.Lang == lang {
			ts = append(ts, tg)
		}
	}
	return ts
}

func TestGenerateAndCommitted(t *testing.T) {
	root := repoRoot(t)
	o := Options{Lang: "go", Shape: "chain", N: 3, Root: root}
	if _, err := Generate(o); err == nil || !strings.Contains(err.Error(), "not implemented yet") {
		t.Fatalf("unregistered lang: %v", err)
	}
	if len(committedOf(root, "go")) != 0 {
		t.Error("nothing is registered, nothing is committed")
	}
	fake(t, true)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	if p.Sources[0].Name != "bench.go" || p.Flows[0].ID != "int-0-0" || p.Flows[0].Fixture != "chain-n3" {
		t.Errorf("not sorted or fixture not set: %v %v", p.Sources, p.Flows)
	}
	if c := p.Meta.Counts; c.Files != 2 || c.Lines != 3 || c.Rows != 2 || !p.Meta.Complete || p.Meta.Toolchain == "" || len(p.Meta.FlowSources) != 4 {
		t.Errorf("meta %+v", p.Meta)
	}
	if _, err := Generate(Options{Lang: "go", Shape: "scc", N: 3, Root: root}); err == nil || !strings.Contains(err.Error(), "not implemented yet") {
		t.Errorf("shape not registered: %v", err)
	}
	var dirs []string
	for _, tg := range committedOf(root, "go") {
		dirs = append(dirs, tg.Dir)
	}
	if got := strings.Join(dirs, " "); got != "perf/go/chain/n12 perf/go/chain/n12-p3 perf/go/chain/n3" {
		t.Errorf("Committed = %s", got)
	}
}

func TestWriteDir(t *testing.T) {
	fake(t, false)
	p, err := Generate(Options{Lang: "go", Shape: "chain", N: 3, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := WriteDir(dir, p); err != nil {
		t.Fatal(err)
	}
	if err := WriteDir(dir, p); err != nil { // its own earlier output is replaced
		t.Fatal(err)
	}
	if m, err := ReadMeta(dir); err != nil || m.Shape != "chain" {
		t.Errorf("ReadMeta: %v %v", m, err)
	}
	if err := CheckDir(dir); err != nil {
		t.Error(err)
	}
	foreign := t.TempDir()
	os.WriteFile(filepath.Join(foreign, "mine.txt"), []byte("x"), 0o644)
	if err := WriteDir(foreign, p); err == nil {
		t.Error("a directory with foreign files must be refused")
	}
	if b, _ := os.ReadFile(filepath.Join(foreign, "mine.txt")); !bytes.Equal(b, []byte("x")) {
		t.Error("foreign file touched")
	}
}

// TestTruthDoesNotImportScale: harness/truth must never import harness/scale, or the Rust shared input hash would change with the
// scale generator (DESIGN.md §6).
func TestTruthDoesNotImportScale(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}
	cmd := exec.Command("go", "list", "-deps", "github.com/yagihash/rivus-bench/harness/truth")
	cmd.Dir = repoRoot(t)
	b, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "rivus-bench/harness/scale") {
		t.Error("harness/truth imports harness/scale")
	}
}
