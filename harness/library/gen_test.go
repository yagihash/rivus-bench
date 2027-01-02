package library

import (
	"go/format"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/axes"
)

const ctorTable = `{
  "lib": [
    "type Opts{F} struct{ raw bool }",
    "",
    "func New{F}(raw bool) *Opts{F} {",
    "\treturn &Opts{F}{raw: raw}",
    "}",
    "",
    "func Run{F}(o *Opts{F}) {",
    "\ts := {SRC}",
    "\temit{F}(s, o)",
    "}",
    "",
    "func emit{F}(s {T}, o *Opts{F}) {",
    "\tif o.raw {",
    "\t\t{SINK}(s)",
    "\t}",
    "}"
  ],
  "ctrl": ["{SINK}(s)", "{SINK}({K})"],
  "ctrl2": ["return &Opts{F}{raw: raw}", "return &Opts{F}{raw: false}"],
  "default": ["gate.Run{F}(gate.New{F}(false))"],
  "user": ["gate.Run{F}(gate.New{F}(true))"]
}`

// plan delivers the cells for the test.
func plan(t *testing.T, cells ...Cell) {
	old := goCells
	goCells = cells
	t.Cleanup(func() { goCells = old })
}

func put(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// tempRoot is a repository root with the module, the runtime and the ctor table.
func tempRoot(t *testing.T, table string) string {
	t.Helper()
	root := t.TempDir()
	srcs, err := filepath.Glob("../rt/go/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range append(srcs, "../../go.mod") {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		to := filepath.Join(root, "harness", "rt", "go", filepath.Base(p))
		if filepath.Base(p) == "go.mod" {
			to = filepath.Join(root, "go.mod")
		}
		put(t, to, b)
	}
	put(t, filepath.Join(TablesDir(root, "go"), "ctor.json"), []byte(table))
	return root
}

func generate(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files, errs := Generate(root, "go")
	if len(errs) > 0 {
		t.Fatal(strings.Join(errs, "\n"))
	}
	return files
}

var probeRE = regexp.MustCompile(`rt\.P\("[^"]*"\)`)

func TestGenerateCtorSame(t *testing.T) {
	plan(t, Cell{"ctor", Same})
	root := tempRoot(t, ctorTable)
	files := generate(t, root)

	const fx, us = "library/go/fixtures/ctor--same/", "library/go/users/ctor--same/"
	want := []string{fx + "gate/gate.go", fx + "go.mod", fx + "start/main.go", us + "fixture.go", us + "go.mod", us + "main.go"}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
		t.Fatalf("files %q, want %q", got, want)
	}
	for _, c := range []struct{ file, text string }{
		{fx + "go.mod", "module examplelib\n"},
		{us + "go.mod", "examplelib => ../../fixtures/ctor--same\n"},
		{fx + "gate/gate.go", `func RunFlowInt(o *OptsFlowInt) {rt.P("gate/gate.go:`},
		{fx + "gate/gate.go", "sink(20)"},
		{fx + "gate/gate.go", `sinkString("c20")`},
		{fx + "gate/gate.go", "return &OptsCtrl2String{raw: false}"},
		{fx + "start/main.go", "gate.RunCtrl2String(gate.NewCtrl2String(false))"},
		{us + "fixture.go", "gate.RunFlowInt(gate.NewFlowInt(true))"},
		{us + "fixture.go", `"RunCtrl2String": RunCtrl2String,`},
	} {
		if !strings.Contains(string(files[c.file]), c.text) {
			t.Errorf("%s has no %q:\n%s", c.file, c.text, files[c.file])
		}
	}
	if got := string(files[us+"main.go"]); got != axes.GoDriver {
		t.Error("main.go is not the driver of the axes set")
	}
	// Without the probes, which are inside the braces, each file is as gofmt writes it.
	for p, b := range files {
		if filepath.Ext(p) != ".go" {
			continue
		}
		plain := probeRE.ReplaceAll(b, nil)
		if p == us+"main.go" { // the driver is not probed
			plain = b
		}
		f, err := format.Source(plain)
		if err != nil {
			t.Errorf("%s: %v", p, err)
		} else if string(f) != string(plain) {
			t.Errorf("%s is not gofmt-ed:\n%s", p, plain)
		}
	}

	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{fx, us} {
		cmd := exec.Command("go", "build", "-buildvcs=false", "-mod=readonly", "-o", t.TempDir()+string(filepath.Separator), "./...")
		cmd.Dir = filepath.Join(root, dir)
		cmd.Env = append(os.Environ(), "GOWORK=off")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("build %s: %v\n%s", dir, err, b)
		}
	}
}

func TestTableErrors(t *testing.T) {
	for _, c := range []struct{ name, old, new, want string }{
		{"no line", `["{SINK}(s)", "{SINK}({K})"]`, `["{SINK}(x)", "{SINK}({K})"]`, "occurs 0 times"},
		{"two lines", `["{SINK}(s)", "{SINK}({K})"]`, `["}", "{SINK}({K})"]`, "not once"},
		{"itself", `["{SINK}(s)", "{SINK}({K})"]`, `["{SINK}(s)", "{SINK}(s)"]`, "with itself"},
		{"not a pair", `["{SINK}(s)", "{SINK}({K})"]`, `["{SINK}(s)"]`, "is not [old line, new line]"},
		{"unknown field", `"default"`, `"defaults"`, "unknown field"},
		{"two lines in one", `"\ts := {SRC}"`, `"\ts := {SRC}\n"`, "is not one line"},
	} {
		t.Run(c.name, func(t *testing.T) {
			plan(t, Cell{"ctor", Same})
			_, errs := Generate(tempRoot(t, strings.Replace(ctorTable, c.old, c.new, 1)), "go")
			if got := strings.Join(errs, "\n"); !strings.Contains(got, c.want) {
				t.Errorf("errors %q, want one with %q", got, c.want)
			}
		})
	}
}

func TestPlanErrors(t *testing.T) {
	for _, c := range []struct {
		name, want string
		cells      []Cell
	}{
		{"unknown placement", `placement "other" is not generated`, []Cell{{"ctor", "other"}}},
		{"unknown way", `"knob": is not a way`, []Cell{{"ctor", Same}, {"knob", Same}}},
		{"cell without a table", "has no table field.json", []Cell{{"ctor", Same}, {"field", Same}}},
		{"table without a cell", "no cell of the plan uses this table", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			plan(t, c.cells...)
			_, errs := Generate(tempRoot(t, ctorTable), "go")
			if got := strings.Join(errs, "\n"); !strings.Contains(got, c.want) {
				t.Errorf("errors %q, want one with %q", got, c.want)
			}
		})
	}
}

// A second generation gives the same bytes, and a second write leaves the trees as the first did, with nothing else in them.
func TestGenerateAndWriteAreIdempotent(t *testing.T) {
	plan(t, Cell{"ctor", Same})
	root := tempRoot(t, ctorTable)
	first := generate(t, root)
	put(t, filepath.Join(Dir(root, "go"), "users", "gone--same", "fixture.go"), []byte("package main\n"))
	for range 2 {
		files := generate(t, root)
		if !maps.EqualFunc(first, files, func(a, b []byte) bool { return string(a) == string(b) }) {
			t.Fatal("the second generation differs from the first")
		}
		if err := Write(root, "go", files); err != nil {
			t.Fatal(err)
		}
		var got []string
		err := filepath.WalkDir(Dir(root, "go"), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				got = append(got, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, slices.Sorted(maps.Keys(first))) {
			t.Fatalf("the tree has %q", got)
		}
	}
	if _, err := os.Stat(filepath.Join(Dir(root, "go"), "users", "gone--same")); !os.IsNotExist(err) {
		t.Errorf("the stale directory is still there: %v", err)
	}
}
