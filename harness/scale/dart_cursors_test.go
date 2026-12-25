package scale

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func dartCursorsProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "cursors", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartCursorsProgram: the classes, the three kinds of places and the driver; every row points at its tokens.
func TestDartCursorsProgram(t *testing.T) {
	p := dartCursorsProgram(t, Options{N: 12, PerFile: 3, Knobs: KnobSet{"impls": 9}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, parts := range map[string][]string{
		"cursors.dart": {"class C0 implements Iterator<int> {\n  C0(this.data);\n  final List<int> data;\n  int pos = -1;\n\n  @override\n  bool moveNext() {\n",
			"  @override\n  String get current {\n", "class s_Node1 {"},
		"u0000.dart": {"void use0(Iterator<int> c) {\n  c.moveNext();\n  sink(0, c.current);\n}",
			"void use1(Iterator<int> c) {\n  c.moveNext();\n  c.moveNext();\n  sink(1, c.current);\n}",
			"void use2(Iterator<int> c) {\n  var acc = 0;\n  while (c.moveNext()) {\n    acc += c.current;\n  }\n  sink(2, acc);\n}"},
		"drive.dart": {"  use0(C0([source(0), 1]));\n", "  use9(C1(Node1(source(9), Node1(1))));\n",
			"  s_use8(s_C8([[sourceString(8)], ['a']]));\n"},
	} {
		for _, w := range parts {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%.3000s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		source, sink := "source(", "sink("
		if f.Type == "string" {
			source, sink = "sourceString(", "sinkString("
		}
		checkAt(t, files, f.Source, source)
		checkAt(t, files, f.Sink, sink)
	}
	// per lane: 12 places, 18 methods, one part function and the driver; 9 implementations and the node
	if c := p.Meta.Counts; c.Functions != 64 || c.Types != 20 || c.Sources != 24 || c.Sinks != 24 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartCursorsBuilds builds and runs programs that are not committed and checks their truth: nine implementations over several
// rounds, in all three cases each, and more places than one part holds.
func TestDartCursorsBuilds(t *testing.T) {
	testtool.Need(t, "dart")
	for _, o := range []Options{
		{N: 30, PerFile: 7, Knobs: KnobSet{"impls": 9}},
		{N: 101, Types: "string", Knobs: KnobSet{"impls": 5}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, dartCursorsProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
