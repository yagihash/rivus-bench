package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func cursorsProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "cursors", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoCursorsProgram: the three kinds of places and the driver, the text is gofmt text and every row points at its tokens.
func TestGoCursorsProgram(t *testing.T) {
	p := cursorsProgram(t, Options{N: 12, PerFile: 3, Knobs: KnobSet{"impls": 9}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
			}
		}
	}
	for name, parts := range map[string][]string{
		"u0000.go": {"func use0(c Cursor) {\n\tc.Next()\n\tsink(0, c.Value())\n}",
			"func use1(c Cursor) {\n\tc.Next()\n\tc.Next()\n\tsink(1, c.Value())\n}",
			"func use2(c Cursor) {\n\tacc := 0\n\tfor c.Next() {\n\t\tacc += c.Value()\n\t}\n\tsink(2, acc)\n}"},
		"drive.go": {"\tuse0(&C0{data: []int{source(0), 1}, pos: -1})\n", "\tuse9(&C1{rest: &Node1{val: source(9), next: &Node1{val: 1}}})\n",
			"\ts_use8(&s_C8{chunks: [][]string{{sourceString(8)}, {\"a\"}}, off: -1})\n"},
	} {
		for _, w := range parts {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		checkAt(t, files, f.Source, "source")
		checkAt(t, files, f.Sink, "sink")
	}
	// per lane: 12 places, 18 methods, one part function and the driver
	if c := p.Meta.Counts; c.Functions != 64 || c.Types != 22 || c.Sources != 24 || c.Sinks != 24 {
		t.Errorf("counts %+v", c)
	}
}

// TestGoCursorsBuilds builds and runs programs that are not committed and checks their truth: nine implementations over several
// rounds, in all three cases each, and more places than one part holds.
func TestGoCursorsBuilds(t *testing.T) {
	needGo(t)
	for _, o := range []Options{
		{N: 30, PerFile: 7, Knobs: KnobSet{"impls": 9}},
		{N: 101, Types: "string", Knobs: KnobSet{"impls": 5}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, cursorsProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
