package scale

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func dartVisitorProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "visitor", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartVisitorProgram: the methods of an active, a passive and a dead visitor, the driver of both -switch forms and every row
// points at its tokens.
func TestDartVisitorProgram(t *testing.T) {
	for sw, want := range []map[string][]string{
		{
			"u0000.dart": {"  int visit0(N0 n, int x) {\n    final r = n.child.accept(this, x);\n    sink(0, r);\n    sink(4, spare);\n    return r + source(0);\n  }\n",
				"  int visit1(N1 n, int x) {\n    return n.child.accept(this, x);\n  }\n", "    sink(5, spare);\n    return source(1);\n"},
			"drive.dart": {"  vs.add(V2());\n", "  final root = N0(N1(Leaf()));\n",
				"  var x = source(3);\n  for (final v in vs) {\n    x = root.accept(v, x);\n  }\n  sink(3, x);\n",
				"  final root = S_N0(S_N1(S_Leaf()));\n"},
		},
		{
			"u0000.dart": {"    final r = n.child.accept(next, x, t);\n    if (t != 2) {\n      return r;\n    }\n    sink(2, r);\n",
				"    return n.child.accept(next, x, t);\n"},
			"drive.dart": {"  (vs[2] as V2).next = vs[0];\n", "  for (final v in vs) {\n    root.accept(v, 1, -1);\n  }\n",
				"    x = root.accept(vs[i - i % 2], x, i);\n"},
		},
	} {
		p := dartVisitorProgram(t, Options{N: 3, PerFile: 3, Knobs: KnobSet{"kinds": 2, "switch": sw}})
		files := map[string]string{}
		for _, s := range p.Sources {
			files[s.Name] = string(s.Text)
		}
		for name, parts := range want {
			for _, w := range parts {
				if !strings.Contains(files[name], w) {
					t.Errorf("switch %d: %s does not have %q:\n%s", sw, name, w, files[name])
				}
			}
		}
		for _, f := range p.Flows {
			checkAt(t, files, f.Source, "source")
			checkAt(t, files, f.Sink, "sink")
		}
		// per lane: 9 of the table, the build part and the driver; -switch 1 adds the link part
		if c := p.Meta.Counts; c.Functions != 22+2*sw || c.Types != 16 || c.Sources != 8 || c.Sinks != 14 {
			t.Errorf("switch %d: counts %+v", sw, c)
		}
	}
}

// TestDartVisitorBuilds builds and runs programs that are not committed and checks their truth: seven kinds with and without
// -switch, and more visitors than one part holds.
func TestDartVisitorBuilds(t *testing.T) {
	testtool.Need(t, "dart")
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"kinds": 7}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"kinds": 7, "switch": 1}},
		{N: 101, Types: "string", Knobs: KnobSet{"switch": 1}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, dartVisitorProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
