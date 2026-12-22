package scale

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func dartHooksProgram(t *testing.T, o Options) (Program, map[string]string) {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "hooks", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	return p, files
}

// TestDartHooksProgram: the factory writes the deep field, the driver calls the methods in the order of the shape and every row points
// at its tokens.
func TestDartHooksProgram(t *testing.T) {
	p, files := dartHooksProgram(t, Options{N: 3})
	for name, want := range map[string][]string{
		"u0000.dart": {"void hook2(Hub h, Obj2 o) {\n  h.add((int x) {\n    o.next.next.next.val = x;\n  });\n}"},
		"hub.dart": {"  load0(vals);\n  build0(h, objs);\n  final x = source(4);\n  stir0(h, x);\n" +
			"  for (var m = 0; 3 * m + 1 < 3; m += 2) {\n    h.swap(3 * m, 3 * m + 1);\n  }\n" +
			"  for (var i = 2; i < 3; i += 3) {\n    h.fire(i, vals[i]);\n  }\n  h.all(source(3));\n" +
			"  for (var i = 0; i < 3; i++) {\n    if (i % 3 != 2) {\n      h.fire(i, vals[i]);\n    }\n  }\n  check0(objs);\n}"},
		"stir.dart":  {"  h.swap(0, 1);\n  h.fire(0, x);\n  h.swap(0, 1);\n  h.all(x);\n  h.swap(1, 2);\n"},
		"parts.dart": {"  final o0 = objs[0] as Obj0;\n  sink(0, o0.next.next.next.val);\n  sink(3, o0.next.next.next.spare);\n"},
	} {
		for _, w := range want {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		checkAt(t, files, f.Source, "source")
		checkAt(t, files, f.Sink, "sink")
	}
	// Per lane: 3 factories, 4 methods, the driver and one part for each of the four phases.
	if c := p.Meta.Counts; c.Functions != 24 || c.Types != 8 || c.Sources != 10 || c.Sinks != 12 || c.Rows != 18 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartHooksParts: the units go into parts of 100 and the stirring calls into functions of -per-func, under a tree with at most 100
// calls per function; a row names the check part that holds its sink.
func TestDartHooksParts(t *testing.T) {
	p, files := dartHooksProgram(t, Options{N: 101, Types: "int", Knobs: KnobSet{"places": 10001, "per-func": 1}})
	for name, want := range map[string][]string{
		"parts.dart": {"void load1(List<int> vals) {\n  vals[100] = source(100);\n}", "void load_1_0(List<int> vals) {\n  load0(vals);\n  load1(vals);\n}"},
		"stir.dart":  {"void stir_1_100(Hub h, int x) {\n  stir10000(h, x);\n}", "  stir_2_0(h, x);\n  stir_2_1(h, x);\n}"},
		"hub.dart":   {"  load_1_0(vals);\n  build_1_0(h, objs);\n", "  stir_3_0(h, x);\n", "  check_1_0(objs);\n"},
	} {
		for _, w := range want {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q", name, w)
			}
		}
	}
	for _, f := range p.Flows {
		if want := map[bool]string{false: "check0", true: "check1"}[f.SinkID%101 >= 100]; f.Func != want {
			t.Errorf("row %s: func %s, want %s", f.ID, f.Func, want)
		}
	}
	// 101 factories, 4 methods, the driver, 3 phases of 2 parts and a root, and 10001 stirring parts under 101 + 2 + 1 functions.
	if c := p.Meta.Counts; c.Functions != 101+4+1+3*3+10001+101+2+1 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartHooksBuilds builds and runs programs that are not committed and checks their truth: short stirring functions, and more units
// than one part holds.
func TestDartHooksBuilds(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart not on PATH")
	}
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"places": 40, "per-func": 3}},
		{N: 101, Types: "string", Knobs: KnobSet{"places": 201, "per-func": 1}},
	} {
		p, _ := dartHooksProgram(t, o)
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
