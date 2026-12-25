package scale

import (
	"path/filepath"
	"strings"
	"testing"
)

func rustVisitorProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "visitor", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustVisitorProgram: the methods of an active, a passive and a dead visitor, the driver of both -switch forms and every row
// points at its tokens.
func TestRustVisitorProgram(t *testing.T) {
	for sw, want := range []map[string][]string{
		{
			"u0000.rs": {"    fn visit0(&self, n: &N0, x: i64) -> i64 {\n        let r = n.child.accept(self, x);\n        sink(0, r);\n        sink(4, self.spare);\n        r + source(0)\n    }\n",
				"    fn visit1(&self, n: &N1, x: i64) -> i64 {\n        n.child.accept(self, x)\n    }\n", "        sink(5, self.spare);\n        source(1)\n",
				"        sink_string(0, &r);\n        sink_string(4, &self.spare);\n        r + &source_string(0)\n"},
			"drive.rs": {"    vs.push(Rc::new(V2::default()));\n", "    let root = N0 { child: Box::new(N1 { child: Box::new(Leaf) }) };\n",
				"    let mut x = source(3);\n    for v in &vs {\n        x = root.accept(v.as_ref(), x);\n    }\n    sink(3, x);\n",
				"    let root = S_N0 { child: Box::new(S_N1 { child: Box::new(S_Leaf) }) };\n"},
		},
		{
			"u0000.rs": {"        let r = n.child.accept(next.as_ref(), x, t);\n        if t != 2 {\n            return r;\n        }\n        sink(2, r);\n",
				"        n.child.accept(next.as_ref(), x, t)\n"},
			"drive.rs": {"    *v2.downcast_ref::<V2>().unwrap().next.borrow_mut() = Some(Rc::downgrade(&vs[0]));\n",
				"    for v in &vs {\n        root.accept(v.as_ref(), 1, -1);\n    }\n", "        x = root.accept(vs[i - i % 2].as_ref(), x, i as i64);\n"},
		},
	} {
		p := rustVisitorProgram(t, Options{N: 3, PerFile: 3, Knobs: KnobSet{"kinds": 2, "switch": sw}})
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

// TestRustVisitorBuilds builds and runs programs that are not committed and checks their truth: seven kinds with and without
// -switch, and more visitors than one part holds.
func TestRustVisitorBuilds(t *testing.T) {
	rustEnvOK(t)
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"kinds": 7}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"kinds": 7, "switch": 1}},
		{N: 101, Types: "string", Knobs: KnobSet{"switch": 1}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, rustVisitorProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
