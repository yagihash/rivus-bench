package scale

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func dartCtxProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "ctxscc", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartCtxsccProgram: a direct and a closure ring call, the extra calls of -calls, the imports of the unit files, the driver and
// every row points at its tokens.
func TestDartCtxsccProgram(t *testing.T) {
	p := dartCtxProgram(t, Options{N: 4, PerFile: 2, Knobs: KnobSet{"calls": 3}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, want := range map[string][]string{
		"u0000.dart": {"import 'ctx.dart';\nimport 'u0001.dart';\n",
			"  if (n > 0) {\n    f1(c, n - 1);\n    f1(c, n - 4);\n    f2(c, n - 4);\n    f3(c, n - 4);\n  }\n",
			"    each(1, (_) => f2(c, n - 1));\n    f0(c, n - 4);\n    f0(c, n - 4);\n  }\n"},
		"u0001.dart": {"import 'ctx.dart';\nimport 'u0000.dart';\n"},
		"ctx.dart": {"  c.w.add(source(8));\n  c.w = <int>{1};\n  for (var r = 0; r < 8; r++) {\n    f0(c, 4);\n  }\n",
			"  sink(9, sum(c.spare));\n", "c.w = <String>{'a'};", "sinkString(8, s_join(c.w));"},
		"run.dart": {"import 'ctx.dart';\n", "void run_string() {\n  s_drive();\n}"},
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
	if c := p.Meta.Counts; c.Functions != 14 || c.Types != 2 || c.Sources != 18 || c.Sinks != 20 || c.Rows != 88 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartCtxsccBuilds builds and runs programs that are not committed and checks their truth: every ring edge through a closure,
// and the largest -calls.
func TestDartCtxsccBuilds(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart not on PATH")
	}
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"closures": 12}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"calls": 8}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, dartCtxProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("%v: %v", o.Knobs, err)
		}
	}
}
