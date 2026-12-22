package scale

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func rustCtxProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "ctxscc", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustCtxsccProgram: a direct and a closure ring call, the extra calls of -calls, the imports of the unit files, the driver and
// every row points at its tokens.
func TestRustCtxsccProgram(t *testing.T) {
	p := rustCtxProgram(t, Options{N: 4, PerFile: 2, Knobs: KnobSet{"calls": 3}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, want := range map[string][]string{
		"u0000.rs": {"use crate::ctx::{Ctx, each, s_Ctx, s_each};\nuse crate::u0001::{f2, f3, s_f2, s_f3};\n",
			"    if n > 0 {\n        f1(c, n - 1);\n        f1(c, n - 4);\n        f2(c, n - 4);\n        f3(c, n - 4);\n    }\n",
			"        each(c, 1, &mut |c| f2(c, n - 1));\n        f0(c, n - 4);\n        f0(c, n - 4);\n    }\n"},
		"u0001.rs": {"use crate::u0000::{f0, s_f0};\n"},
		"ctx.rs": {"    c.w.insert(source(8));\n    c.w = BTreeSet::from([1]);\n    for _ in 0..8 {\n        f0(&mut c, 4);\n    }\n",
			"    sink(9, sum(&c.spare));\n", `c.w = BTreeSet::from(["a".to_string()]);`, "sink_string(8, &s_join(&c.w));"},
		"run.rs": {"pub fn run_string() {\n    crate::ctx::s_drive();\n}"},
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

// TestRustCtxsccBuilds builds and runs programs that are not committed and checks their truth: every ring edge through a closure,
// and the largest -calls.
func TestRustCtxsccBuilds(t *testing.T) {
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
	}
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"closures": 12}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"calls": 8}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, rustCtxProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("%v: %v", o.Knobs, err)
		}
	}
}
