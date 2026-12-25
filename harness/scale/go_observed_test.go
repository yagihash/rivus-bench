package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func goObservedProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "observed", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoObservedProgram: the shared types, a type per computed value, the columns and the driver; the text is gofmt text and
// every row points at its tokens.
func TestGoObservedProgram(t *testing.T) {
	p := goObservedProgram(t, Options{N: 3, Knobs: KnobSet{"reads": 2, "chain": 2}})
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
		"observed.go": {"type Follower interface {", "type s_Getter interface {\n\tValue() string\n}", "func (w *s_Watch) Refresh() {",
			"\tif next == it.self.Value() {\n"},
		"u0000.go": {"type Formula5 struct {\n\tItem\n\tleft  Getter\n\tright Getter\n\tready bool\n}",
			"func (f *Formula5) Value() int {\n\tif !f.ready {\n\t\tf.ready = true\n\t\tf.Set(f.left.Value() + f.right.Value())\n\t}\n" +
				"\treturn f.Item.Value()\n}",
			"func column1() {\n\tbase := newItem(0)\n\tother := newItem(1)\n\tstep0 := &Formula2{left: base, right: other}\n" +
				"\tstep0.self = step0\n\tbase.Follow(step0)\n\tother.Follow(step0)\n\tstep1 := &Formula3{left: step0, right: other}\n" +
				"\tstep1.self = step1\n\tstep0.Follow(step1)\n\tother.Follow(step1)\n" +
				"\tstep1.Follow(newWatch(step1, func(v int) { sink(1, v) }))\n\tbase.Set(source(1))\n}",
			"\tbase.Set(sourceString(2))\n"},
		"drive.go": {"\tcolumn0()\n\tcolumn1()\n\tcolumn2()\n"},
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
	// per lane: 3 columns, 12 methods of 6 computed values, 4 shared methods, newItem, newWatch, one part function and the
	// driver; 6 types of values and Follower, Getter, Item and Watch
	if c := p.Meta.Counts; c.Functions != 46 || c.Types != 20 || c.Sources != 6 || c.Sinks != 6 {
		t.Errorf("counts %+v", c)
	}
}

// TestGoObservedBuilds builds and runs programs that are not committed and checks their truth: both knobs together over several
// files, and more columns than one part holds.
func TestGoObservedBuilds(t *testing.T) {
	needGo(t)
	for _, o := range []Options{
		{N: 30, PerFile: 7, Knobs: KnobSet{"reads": 2, "chain": 4}},
		{N: 101, Types: "string"},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, goObservedProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
