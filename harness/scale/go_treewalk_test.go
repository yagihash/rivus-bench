package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func treeProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "treewalk", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoTreewalkProgram: a live, a plain and a dead kind, the wiring, the text is gofmt text and every row points at its tokens.
func TestGoTreewalkProgram(t *testing.T) {
	p := treeProgram(t, Options{N: 4, PerFile: 2, Types: "int"})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
			}
		}
	}
	for name, want := range map[string][]string{
		"u0000.go": {"\tr := x + source(0)\n\tsink(0, r)\n\tk.Each(func(ch Part) { r = ch.Walk(r) })\n", "\tr := x + 11\n\tsink(1, r)\n",
			"\tk.left = parts[3]\n\tk.parent = parts[0]\n"},
		"u0001.go": {"\tk.spare = source(2)\n\tr := x + 13\n\tsink(3, k.own)\n"},
		"run.go":   {"\tk3 := &K3{own: 13}\n", "\tk0.link(parts)\n", "\tparts[0].Walk(0)\n"},
	} {
		for _, w := range want {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		checkAt(t, files, f.Source, "source(")
		checkAt(t, files, f.Sink, "sink(")
	}
	if c := p.Meta.Counts; c.Functions != 13 || c.Types != 5 || c.Sources != 3 || c.Sinks != 4 {
		t.Errorf("counts %+v", c)
	}
}

// TestGoTreewalkBuilds generates sizes that are not committed, builds and runs them and checks their truth.
func TestGoTreewalkBuilds(t *testing.T) {
	needGo(t)
	for _, n := range []int{50, 100, 300} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, treeProgram(t, Options{N: n, PerFile: 25})); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
	}
}
