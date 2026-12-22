package scale

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func rustHooksProgram(t *testing.T, o Options) (Program, map[string]string) {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "hooks", repoRoot(t)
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

// TestRustHooksProgram: the factory moves the object into a closure that writes its deep field, the driver calls the methods in the
// order of the shape and every row points at its tokens.
func TestRustHooksProgram(t *testing.T) {
	p, files := rustHooksProgram(t, Options{N: 3})
	for name, want := range map[string][]string{
		"u0000.rs": {"pub fn hook2(h: &Hub, o: Rc<Obj2>) {\n    h.add(Rc::new(move |x: i64| o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.set(x)));\n}",
			"h.add(Rc::new(move |x: String| *o.next.as_ref().unwrap().next.as_ref().unwrap().next.as_ref().unwrap().val.borrow_mut() = x));"},
		"hub.rs": {"    crate::parts::load0(&mut vals);\n    crate::parts::build0(&h, &mut objs);\n    let x = source(4);\n" +
			"    crate::stir::stir0(&h, x);\n    for m in (0..).step_by(2).take_while(|m| 3 * m + 1 < 3) {\n        h.swap(3 * m, 3 * m + 1);\n    }\n" +
			"    for i in (2..3).step_by(3) {\n        h.fire(i, vals[i]);\n    }\n    h.all(source(3));\n" +
			"    for i in 0..3 {\n        if i % 3 != 2 {\n            h.fire(i, vals[i]);\n        }\n    }\n    crate::parts::check0(&objs);\n}"},
		"stir.rs": {"    h.swap(0, 1);\n    h.fire(0, x);\n    h.swap(0, 1);\n    h.all(x);\n    h.swap(1, 2);\n", "    h.all(x.clone());\n"},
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

// TestRustHooksParts: the units go into parts of 100 and the stirring calls into functions of -per-func, under a tree with at most 100
// calls per function; a row names the check part that holds its sink.
func TestRustHooksParts(t *testing.T) {
	p, files := rustHooksProgram(t, Options{N: 101, Types: "int", Knobs: KnobSet{"places": 10001, "per-func": 1}})
	for name, want := range map[string][]string{
		"parts.rs": {"pub fn load1(vals: &mut [i64]) {\n    vals[100] = source(100);\n}", "pub fn load_1_0(vals: &mut [i64]) {\n    load0(vals);\n    load1(vals);\n}"},
		"stir.rs":  {"pub fn stir_1_100(h: &Hub, x: i64) {\n    stir10000(h, x);\n}", "    stir_2_0(h, x);\n    stir_2_1(h, x);\n}"},
		"hub.rs":   {"    crate::parts::load_1_0(&mut vals);\n    crate::parts::build_1_0(&h, &mut objs);\n", "    crate::stir::stir_3_0(&h, x);\n", "    crate::parts::check_1_0(&objs);\n"},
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

// TestRustHooksBuilds builds and runs programs that are not committed and checks their truth: short stirring functions, and more units
// than one part holds.
func TestRustHooksBuilds(t *testing.T) {
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
	}
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"places": 40, "per-func": 3}},
		{N: 101, Types: "string", Knobs: KnobSet{"places": 201, "per-func": 1}},
	} {
		p, _ := rustHooksProgram(t, o)
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
