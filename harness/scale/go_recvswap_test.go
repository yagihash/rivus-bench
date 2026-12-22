package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func recvProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "recvswap", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoRecvswapProgram: the receiver is rebound in put, call k is on spine[k mod D] with sources in the even and every third call,
// the text is gofmt text and every row points at its tokens.
func TestGoRecvswapProgram(t *testing.T) {
	p := recvProgram(t, Options{N: 3, Types: "int"})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text: %v", s.Name, err)
			}
		}
	}
	for name, want := range map[string]string{
		"tree.go":  "n = n.kids[0]\n",
		"u0000.go": "\tspine[0].put(source(0), source(2), 3)\n\tspine[1].put(1, 1, 3)\n\tspine[0].put(source(1), 1, 3)\n",
		"run.go":   "\tspine := build(5)\n\td0(spine)\n\treadout(spine[0])\n",
	} {
		if !strings.Contains(files[name], want) {
			t.Errorf("%s does not have %q:\n%s", name, want, files[name])
		}
	}
	for _, f := range p.Flows {
		checkAt(t, files, f.Source, "source(")
		checkAt(t, files, f.Sink, "sink(")
	}
	if c := p.Meta.Counts; c.Functions != 4 || c.Types != 1 || c.Sources != 3 || c.Sinks != 15 {
		t.Errorf("counts %+v", c)
	}
}

// TestGoRecvswapBuilds generates N = 2000 (and a small one with the deepest spine), builds and runs it and checks its truth.
func TestGoRecvswapBuilds(t *testing.T) {
	needGo(t)
	for _, o := range []Options{{N: 2000}, {N: 30, PerFile: 7, Types: "string", Knobs: KnobSet{"depth": 30}}} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, recvProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("n=%d: %v", o.N, err)
		}
	}
}
