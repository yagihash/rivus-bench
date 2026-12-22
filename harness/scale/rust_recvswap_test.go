package scale

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func rustRecvProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "recvswap", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustRecvswapProgram: put rebinds its receiver, the driver moves a cursor along kids[0] and back to the root, call k has sources
// in the even and every third call, and every row points at its tokens.
func TestRustRecvswapProgram(t *testing.T) {
	p := rustRecvProgram(t, Options{N: 3, Types: "int"})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, want := range map[string]string{
		"tree.rs": "    pub fn put(mut self: &mut Self, a: i64, b: i64, steps: usize) {\n",
		"u0000.rs": "    let mut n: &mut Node = &mut *root;\n    n.put(source(0), source(2), 3);\n    n = &mut n.kids[0];\n" +
			"    n.put(1, 1, 3);\n    n = &mut *root;\n    n.put(source(1), 1, 3);\n}\n",
		"run.rs": "    let mut root = crate::tree::build(5);\n    crate::u0000::d0(&mut root);\n    crate::readout::readout(&root);\n",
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

// TestRustRecvswapSplit: a driver walks to its starting node first, readout is split by -per-file spine nodes, each part calling the
// next, and a row names the part that holds its sink.
func TestRustRecvswapSplit(t *testing.T) {
	p := rustRecvProgram(t, Options{N: 12, PerFile: 5, Types: "int"})
	if want := "    let mut n: &mut Node = &mut *root;\n    for _ in 0..5 {\n        n = &mut n.kids[0];\n    }\n"; !strings.Contains(srcText(p, "u0001.rs"), want) {
		t.Errorf("u0001.rs does not have %q:\n%s", want, srcText(p, "u0001.rs"))
	}
	text := srcText(p, "readout.rs")
	if want := "    n = &n.kids[0];\n    readout1(n);\n}\n\npub fn readout1(mut n: &Node) {\n    sink(15, n.s);\n"; !strings.Contains(text, want) {
		t.Errorf("readout.rs does not have %q:\n%s", want, text)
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

// TestRustRecvswapBuilds generates N = 500 (and a small one with the deepest spine), builds and runs it and checks its truth.
// RECVSWAP_N sets another size for a manual run.
func TestRustRecvswapBuilds(t *testing.T) {
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
	}
	n := 500
	if v, err := strconv.Atoi(os.Getenv("RECVSWAP_N")); err == nil {
		n = v
	}
	for _, o := range []Options{{N: n}, {N: 30, PerFile: 7, Types: "string", Knobs: KnobSet{"depth": 30}}} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, rustRecvProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("n=%d: %v", o.N, err)
		}
	}
}
