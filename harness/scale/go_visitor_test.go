package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func visitorProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "visitor", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoVisitorProgram: the methods of an active, a passive and a dead visitor, the driver of both -switch forms, the text is gofmt
// text and every row points at its tokens.
func TestGoVisitorProgram(t *testing.T) {
	for sw, want := range []map[string][]string{
		{
			"u0000.go": {"func (v *V0) Visit0(n *N0, x int) int {\n\tr := n.child.Accept(v, x)\n\tsink(0, r)\n\tsink(4, v.spare)\n\treturn r + source(0)\n}",
				"func (v *V0) Visit1(n *N1, x int) int {\n\treturn n.child.Accept(v, x)\n}", "\tsink(5, v.spare)\n\treturn source(1)\n"},
			"nodes.go": {"func new0() Node {\n\treturn &N0{child: new1()}\n}", "func new1() Node {\n\treturn &N1{child: &Leaf{}}\n}"},
			"drive.go": {"\tx := source(3)\n\tfor _, v := range vs {\n\t\tx = root.Accept(v, x)\n\t}\n\tsink(3, x)\n"},
		},
		{
			"u0000.go": {"\tr := n.child.Accept(v.next, x, t)\n\tif t != 2 {\n\t\treturn r\n\t}\n\tsink(2, r)\n", "\treturn n.child.Accept(v.next, x, t)\n"},
			"drive.go": {"\tvs[2].(*V2).next = vs[0]\n", "\tfor _, v := range vs {\n\t\troot.Accept(v, 1, -1)\n\t}\n", "\t\tx = root.Accept(vs[i-i%2], x, i)\n"},
		},
	} {
		p := visitorProgram(t, Options{N: 3, PerFile: 3, Types: "int", Knobs: KnobSet{"kinds": 2, "switch": sw}})
		files := map[string]string{}
		for _, s := range p.Sources {
			files[s.Name] = string(s.Text)
			if strings.HasSuffix(s.Name, ".go") {
				if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
					t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
				}
			}
		}
		for name, parts := range want {
			for _, w := range parts {
				if !strings.Contains(files[name], w) {
					t.Errorf("switch %d: %s does not have %q:\n%s", sw, name, w, files[name])
				}
			}
		}
		for _, f := range p.Flows {
			checkAt(t, files, f.Source, "source(")
			checkAt(t, files, f.Sink, "sink(")
		}
		// 9 of the table, 2 constructors, the build part and its root, the driver; -switch 1 adds the link part and its root
		if c := p.Meta.Counts; c.Functions != 14+2*sw || c.Types != 8 || c.Sources != 4 || c.Sinks != 7 {
			t.Errorf("switch %d: counts %+v", sw, c)
		}
	}
}

// TestGoVisitorBuilds builds and runs programs that are not committed and checks their truth: seven kinds with and without -switch,
// and more visitors than one part holds.
func TestGoVisitorBuilds(t *testing.T) {
	needGo(t)
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"kinds": 7}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"kinds": 7, "switch": 1}},
		{N: 101, Types: "string", Knobs: KnobSet{"switch": 1}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, visitorProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
