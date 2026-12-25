package scale

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func dartObservedProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "observed", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartObservedProgram: the shared classes, a class per computed value, the columns and the driver; every row points at its
// tokens.
func TestDartObservedProgram(t *testing.T) {
	p := dartObservedProgram(t, Options{N: 3, Knobs: KnobSet{"reads": 2, "chain": 2}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, parts := range map[string][]string{
		"observed.dart": {"abstract interface class Follower {", "class Item {", "class s_Watch implements s_Follower {",
			"  set value(String next) {\n"},
		"u0000.dart": {"class Formula5 extends Item implements Follower {\n  Formula5(this._left, this._right) : super(0);\n",
			"  int get value {\n    if (!_ready) {\n      _ready = true;\n      value = _left.value + _right.value;\n    }\n",
			"void column1() {\n  final base = Item(0);\n  final other = Item(1);\n  final step0 = Formula2(base, other);\n" +
				"  base.follow(step0);\n  other.follow(step0);\n  final step1 = Formula3(step0, other);\n  step0.follow(step1);\n" +
				"  other.follow(step1);\n  step1.follow(Watch(step1, (v) => sink(1, v)));\n  base.value = source(1);\n}",
			"  base.value = sourceString(2);\n"},
		"drive.dart": {"  column0();\n  column1();\n  column2();\n"},
	} {
		for _, w := range parts {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%.4000s", name, w, files[name])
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
	// per lane: 3 columns, 12 methods of 6 computed values, 4 shared methods, one part function and the driver; 6 classes and 3 shared
	if c := p.Meta.Counts; c.Functions != 42 || c.Types != 18 || c.Sources != 6 || c.Sinks != 6 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartObservedBuilds builds and runs programs that are not committed and checks their truth: both knobs together over several
// files, and more columns than one part holds.
func TestDartObservedBuilds(t *testing.T) {
	testtool.Need(t, "dart")
	for _, o := range []Options{
		{N: 30, PerFile: 7, Knobs: KnobSet{"reads": 2, "chain": 4}},
		{N: 101, Types: "string"},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, dartObservedProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
