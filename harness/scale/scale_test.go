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
		{"bigdep pkgs", func(o *Options) { o.Shape = "bigdep"; o.Pkgs = 2 }, "not P packages"},
		{"api on chain", func(o *Options) { o.API = 2 }, "only bigdep"},
		{"api 1", func(o *Options) { o.Shape = "bigdep"; o.API = 1 }, "-api 1"},
		{"api negative", func(o *Options) { o.Shape = "bigdep"; o.API = -3 }, "-api -3"},
		{"api above n", func(o *Options) { o.Shape = "bigdep"; o.N = 12; o.API = 13 }, "-api 13"},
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
	// The test sees only its own registrations: the real languages and shapes are put aside and come back afterwards.
	savedL, savedR, savedP := langs, renderers, pkgsShapes
	langs, renderers, pkgsShapes = map[string]Checker{}, map[key]Renderer{}, map[key]bool{}
	t.Cleanup(func() { langs, renderers, pkgsShapes = savedL, savedR, savedP })
	RegisterLang("go", func(dir string, m Meta) error { return nil })
	RegisterShape("go", "chain", func(o Options) (Program, error) {
		return Program{Sources: []Source{{"u0000.go", []byte("package main\n")}, {"bench.go", []byte("package main\n\n")}},
			Flows: []Flow{{Flow: false, ID: "int-1-0", SrcID: 1, Type: "int"}, {Flow: true, ID: "int-0-0", Type: "int"}}}, nil
	})
	if pkgs {
		RegisterPkgs("go", "chain")
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..")
}

func TestGenerateAndCommitted(t *testing.T) {
	root := repoRoot(t)
	o := Options{Lang: "go", Shape: "chain", N: 3, Root: root}
	fake(t, true)
	if _, err := Generate(Options{Lang: "dart", Shape: "chain", N: 3, Root: root}); err == nil || !strings.Contains(err.Error(), "not implemented yet") {
		t.Fatalf("unregistered lang: %v", err)
	}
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
	for _, tg := range Committed(root) {
		if tg.Opts.Lang == "go" {
			dirs = append(dirs, tg.Dir)
		}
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
	// A file the user added to a program's directory is not deleted: the directory no longer holds what its meta counts.
	extra := filepath.Join(dir, "notes", "mine.txt")
	os.MkdirAll(filepath.Dir(extra), 0o755)
	os.WriteFile(extra, []byte("y"), 0o644)
	if err := WriteDir(dir, p); err == nil || !strings.Contains(err.Error(), "edited") {
		t.Errorf("a program directory with an added file must be refused: %v", err)
	}
	if b, _ := os.ReadFile(extra); string(b) != "y" {
		t.Error("added file touched")
	}
	os.RemoveAll(filepath.Dir(extra))
	if err := WriteDir(dir, p); err != nil {
		t.Errorf("the program is back to what it counts: %v", err)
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
// scale generator (docs/SPEC.md §6).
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

func TestPruneCommitted(t *testing.T) {
	fake(t, false)
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "truth", "go"), 0o755)
	b, _ := os.ReadFile(filepath.Join(repoRoot(t), "truth", "go", "_meta.json"))
	os.WriteFile(filepath.Join(root, "truth", "go", "_meta.json"), b, 0o644)
	for _, tg := range Committed(root) {
		p, err := Generate(tg.Opts)
		if err != nil {
			t.Fatal(err)
		}
		if err := WriteDir(filepath.Join(root, tg.Dir), p); err != nil {
			t.Fatal(err)
		}
	}
	stale := filepath.Join(root, "perf", "go", "chain", "n99")
	p, _ := Generate(Options{Lang: "go", Shape: "chain", N: 99, Root: root})
	if err := WriteDir(stale, p); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "perf", "go", "chain", "notes") // no meta.json: not ours
	os.MkdirAll(other, 0o755)
	gone, err := PruneCommitted(root, "go")
	if err != nil || strings.Join(gone, " ") != "perf/go/chain/n99" {
		t.Fatalf("pruned %v, %v", gone, err)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Error("stale program left")
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("a directory that is not a program was removed")
	}
	if gone, _ := PruneCommitted(root, "go"); len(gone) != 0 {
		t.Errorf("a second run removed %v", gone)
	}
}

// TestBigdepScaleMeta: the -api option and the meta fields of bigdep, and that another shape's meta has none of them.
func TestBigdepScaleMeta(t *testing.T) {
	fake(t, false)
	RegisterShape("go", "bigdep", func(o Options) (Program, error) {
		return Program{Sources: []Source{{"bench.go", []byte("package main\n")}}, Flows: []Flow{{ID: "int-0-0", Flow: true, Type: "int"}}}, nil
	})
	root := repoRoot(t)
	for _, c := range []struct{ n, api, want int }{{3, 0, 2}, {12, 0, 6}, {100, 0, 24}, {12, 12, 12}, {100, 25, 25}} {
		p, err := Generate(Options{Lang: "go", Shape: "bigdep", N: c.n, API: c.api, Root: root})
		if err != nil {
			t.Fatal(err)
		}
		if p.Meta.API != c.want || p.Meta.Counts.LibFuncs != c.n {
			t.Errorf("n=%d api=%d: meta api %d library_functions %d", c.n, c.api, p.Meta.API, p.Meta.Counts.LibFuncs)
		}
	}
	p, err := Generate(Options{Lang: "go", Shape: "chain", N: 3, Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if b := string(MetaJSON(p.Meta)); strings.Contains(b, "api") || strings.Contains(b, "library") {
		t.Errorf("chain meta has bigdep fields: %s", b)
	}
	if _, err := Generate(Options{Lang: "go", Shape: "bigdep", N: 12, API: 13, Root: root}); err == nil {
		t.Error("api above n generated")
	}
}

// TestKnobDefaultFollowsN: the size of a knob whose default follows N is not known without N, so asking the set for it panics.
func TestKnobDefaultFollowsN(t *testing.T) {
	if v := (KnobSet{"depth": 7}).Knob("depth"); v != 7 {
		t.Errorf("given depth = %d", v)
	}
	if v := (Options{N: 12}).knob("depth"); v != DefaultDepth(12) {
		t.Errorf("default depth = %d", v)
	}
	defer func() {
		if recover() == nil {
			t.Error("Knob(depth) without a value did not panic")
		}
	}()
	KnobSet(nil).Knob("depth")
}

// TestMaxNTakesTheLowerCap: max_n is the lower of the shape's cap and the one the renderer set for its language.
func TestMaxNTakesTheLowerCap(t *testing.T) {
	fake(t, false)
	lang := 0
	RegisterShape("go", "treewalk", func(o Options) (Program, error) { return Program{Meta: Meta{MaxN: lang}}, nil })
	for _, c := range []struct{ lang, want int }{{0, TreewalkMaxN}, {TreewalkMaxN / 2, TreewalkMaxN / 2}, {TreewalkMaxN * 2, TreewalkMaxN}} {
		lang = c.lang
		p, err := Generate(Options{Lang: "go", Shape: "treewalk", N: 3, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		if p.Meta.MaxN != c.want {
			t.Errorf("language cap %d: max_n %d, want %d", c.lang, p.Meta.MaxN, c.want)
		}
	}
}
