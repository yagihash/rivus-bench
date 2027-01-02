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
  "ctrl2": ["return &Opts{F}{raw: raw}", "return &Opts{F}{raw: false}"],
  "off": ["gate.Run{F}(gate.New{F}(false))"],
  "on": ["gate.Run{F}(gate.New{F}(true))"]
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

func TestGenerateCtorMain(t *testing.T) {
	plan(t, Cell{"ctor", Main})
	root := tempRoot(t, ctorTable)
	files := generate(t, root)

	const fx = "library/go/fixtures/ctor--main/"
	want := []string{fx + "gate/gate.go", fx + "go.mod", fx + "start/main.go"}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
		t.Fatalf("files %q, want %q", got, want)
	}
	for _, c := range []struct{ file, text string }{
		{fx + "go.mod", "module examplelib\n"},
		{fx + "gate/gate.go", `func RunFlowInt(o *OptsFlowInt) {rt.P("gate/gate.go:`},
		{fx + "gate/gate.go", "sink(s)"},
		{fx + "gate/gate.go", "return &OptsCtrl2String{raw: false}"},
		{fx + "gate/gate.go", "return &OptsCtrlString{raw: raw}"},
	} {
		if !strings.Contains(string(files[c.file]), c.text) {
			t.Errorf("%s has no %q:\n%s", c.file, c.text, files[c.file])
		}
	}
	main := probeRE.ReplaceAllString(string(files[fx+"start/main.go"]), "")
	for _, text := range []string{
		"func flowInt() {\n\tgate.RunFlowInt(gate.NewFlowInt(true))\n}",
		"func ctrlInt() {\n\tgate.RunCtrlInt(gate.NewCtrlInt(false))\n}",
		"func ctrl2String() {\n\tgate.RunCtrl2String(gate.NewCtrl2String(true))\n}",
		"func main() {\n\tflowInt()\n\tctrlInt()\n\tctrl2Int()\n\tflowString()\n\tctrlString()\n\tctrl2String()\n}",
	} {
		if !strings.Contains(main, text) {
			t.Errorf("start/main.go has no %q:\n%s", text, main)
		}
	}
	// Without the probes, which are inside the braces, each file is as gofmt writes it.
	for p, b := range files {
		if filepath.Ext(p) != ".go" {
			continue
		}
		plain := probeRE.ReplaceAll(b, nil)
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
	cmd := exec.Command("go", "build", "-buildvcs=false", "-mod=readonly", "-o", t.TempDir()+string(filepath.Separator), "./...")
	cmd.Dir = filepath.Join(root, fx)
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("build: %v\n%s", err, b)
	}
}

func TestTableErrors(t *testing.T) {
	for _, c := range []struct{ name, old, new, want string }{
		{"no line", `["return &Opts{F}{raw: raw}",`, `["return nil",`, "occurs 0 times"},
		{"two lines", `["return &Opts{F}{raw: raw}",`, `["}",`, "not once"},
		{"itself", `"return &Opts{F}{raw: false}"]`, `"return &Opts{F}{raw: raw}"]`, "with itself"},
		{"not a pair", `, "return &Opts{F}{raw: false}"]`, `]`, "is not [old line, new line]"},
		{"unknown field", `"off"`, `"offs"`, "unknown field"},
		{"two lines in one", `"\ts := {SRC}"`, `"\ts := {SRC}\n"`, "is not one line"},
		{"unknown slot", `{SINK}(s)`, `{SNK}(s)`, "the slot {SNK}"},
	} {
		t.Run(c.name, func(t *testing.T) {
			plan(t, Cell{"ctor", Main})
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
		{"unknown way", `"knob": is not a way`, []Cell{{"ctor", Main}, {"knob", Main}}},
		{"cell without a table", "has no table field.json", []Cell{{"ctor", Main}, {"field", Main}}},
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
	plan(t, Cell{"ctor", Main})
	root := tempRoot(t, ctorTable)
	first := generate(t, root)
	put(t, filepath.Join(Dir(root, "go"), "fixtures", "gone--main", "start", "main.go"), []byte("package main\n"))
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
	if _, err := os.Stat(filepath.Join(Dir(root, "go"), "fixtures", "gone--main")); !os.IsNotExist(err) {
		t.Errorf("the stale directory is still there: %v", err)
	}
}
