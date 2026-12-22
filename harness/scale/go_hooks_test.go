package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func hooksProgram(t *testing.T, o Options) (Program, map[string]string) {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "hooks", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
			}
		}
	}
	return p, files
}

// TestGoHooksProgram: the factory writes the deep field, the driver calls the methods in the order of the shape, the text is gofmt
// text and every row points at its tokens.
func TestGoHooksProgram(t *testing.T) {
	p, files := hooksProgram(t, Options{N: 3})
	for name, want := range map[string][]string{
		"u0000.go": {"func hook2(h *Hub, o *Obj2) {\n\th.add(func(x int) { o.next.next.next.val = x })\n}"},
		"hub.go": {"\tload0(vals)\n\tbuild0(h, objs)\n\tx := source(4)\n\tstir0(h, x)\n\tfor m := 0; 3*m+1 < 3; m += 2 {\n" +
			"\t\th.swap(3*m, 3*m+1)\n\t}\n\tfor i := 2; i < 3; i += 3 {\n\t\th.fire(i, vals[i])\n\t}\n\th.all(source(3))\n" +
			"\tfor i := 0; i < 3; i++ {\n\t\tif i%3 != 2 {\n\t\t\th.fire(i, vals[i])\n\t\t}\n\t}\n\tcheck0(objs)\n}"},
		"stir.go":  {"\th.swap(0, 1)\n\th.fire(0, x)\n\th.swap(0, 1)\n\th.all(x)\n\th.swap(1, 2)\n"},
		"parts.go": {"\to0 := objs[0].(*Obj0)\n\tsink(0, o0.next.next.next.val)\n\tsink(3, o0.next.next.next.spare)\n"},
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

// TestGoHooksParts: the units go into parts of 100 and the stirring calls into functions of -per-func, under a tree with at most 100
// calls per function; a row names the check part that holds its sink.
func TestGoHooksParts(t *testing.T) {
	p, files := hooksProgram(t, Options{N: 101, Types: "int", Knobs: KnobSet{"places": 10001, "per-func": 1}})
	for name, want := range map[string][]string{
		"parts.go": {"func load1(vals []int) {\n\tvals[100] = source(100)\n}", "func load_1_0(vals []int) {\n\tload0(vals)\n\tload1(vals)\n}"},
		"stir.go":  {"func stir_1_100(h *Hub, x int) {\n\tstir10000(h, x)\n}", "\tstir_2_0(h, x)\n\tstir_2_1(h, x)\n}"},
		"hub.go":   {"\tload_1_0(vals)\n\tbuild_1_0(h, objs)\n", "\tstir_3_0(h, x)\n", "\tcheck_1_0(objs)\n"},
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

// TestGoHooksBuilds builds and runs programs that are not committed and checks their truth: short stirring functions, and more units
// than one part holds.
func TestGoHooksBuilds(t *testing.T) {
	needGo(t)
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"places": 40, "per-func": 3}},
		{N: 101, Types: "string", Knobs: KnobSet{"places": 201, "per-func": 1}},
	} {
		p, _ := hooksProgram(t, o)
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
