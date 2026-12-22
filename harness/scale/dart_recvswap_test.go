package scale

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func dartRecvProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "recvswap", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartRecvswapProgram: put moves a local that starts as `this`, call k is on spine[k mod D] with sources in the even and every
// third call, and every row points at its tokens.
func TestDartRecvswapProgram(t *testing.T) {
	p := dartRecvProgram(t, Options{N: 3, Types: "int"})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, want := range map[string]string{
		"tree.dart":  "    var n = this;\n",
		"u0000.dart": "  spine[0].put(source(0), source(2), 3);\n  spine[1].put(1, 1, 3);\n  spine[0].put(source(1), 1, 3);\n",
		"run.dart":   "  final spine = build(5);\n  d0(spine);\n  readout(spine[0]);\n",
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

// TestDartRecvswapReadoutSplit: readout is split by -per-file spine nodes, each part calling the next, and a row names the part that
// holds its sink.
func TestDartRecvswapReadoutSplit(t *testing.T) {
	p := dartRecvProgram(t, Options{N: 12, PerFile: 5, Types: "int"})
	text := srcText(p, "readout.dart")
	if want := "  n = n.kids[0];\n  readout1(n);\n}\n\nvoid readout1(Node n) {\n  sink(15, n.s);\n"; !strings.Contains(text, want) {
		t.Errorf("readout.dart does not have %q:\n%s", want, text)
	}
	for _, f := range p.Flows {
		if want := map[bool]string{false: "readout", true: "readout1"}[f.SinkID >= 15]; f.Func != want {
			t.Errorf("row %s: func %s, want %s", f.ID, f.Func, want)
		}
	}
	// put, build, two readout parts and three drivers.
	if c := p.Meta.Counts; c.Functions != 7 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartRecvswapBuilds generates N = 500 (and a small one with the deepest spine), builds and runs it and checks its truth.
// RECVSWAP_N sets another size for a manual run.
func TestDartRecvswapBuilds(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart not on PATH")
	}
	n := 500
	if v, err := strconv.Atoi(os.Getenv("RECVSWAP_N")); err == nil {
		n = v
	}
	for _, o := range []Options{{N: n}, {N: 30, PerFile: 7, Types: "string", Knobs: KnobSet{"depth": 30}}} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, dartRecvProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("n=%d: %v", o.N, err)
		}
	}
}
