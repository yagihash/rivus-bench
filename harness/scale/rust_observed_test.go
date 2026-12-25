package scale

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func rustObservedProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "observed", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustObservedProgram: the shared traits and types, a type per computed value, the columns and the driver; every row points
// at its tokens.
func TestRustObservedProgram(t *testing.T) {
	p := rustObservedProgram(t, Options{N: 3, Knobs: KnobSet{"reads": 2, "chain": 2}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, parts := range map[string][]string{
		"observed.rs": {"pub trait Follower {", "pub trait S_Observable {", "impl S_Follower for S_Watch {",
			"        if next == self.value() {\n", "        let followers = self.item().followers.borrow().clone();\n"},
		"u0000.rs": {"pub struct Formula5 {\n    item: Item,\n    left: Rc<dyn Observable>,\n    right: Rc<dyn Observable>,\n",
			"    fn value(&self) -> i64 {\n        if !self.ready.get() {\n            self.ready.set(true);\n" +
				"            self.set(self.left.value() + self.right.value());\n        }\n        self.item.held.get()\n    }",
			"            self.set(self.left.value() + &self.right.value());\n",
			"pub fn column1() {\n    let base = Rc::new(Item::new(0));\n    let other = Rc::new(Item::new(1));\n" +
				"    let step0 = Rc::new(Formula2 { item: Item::new(0), left: base.clone(), right: other.clone(), ready: Cell::new(false) });\n" +
				"    base.follow(&step0);\n    other.follow(&step0);\n" +
				"    let step1 = Rc::new(Formula3 { item: Item::new(0), left: step0.clone(), right: other.clone(), ready: Cell::new(false) });\n" +
				"    step0.item.follow(&step1);\n    other.follow(&step1);\n" +
				"    let watch = Rc::new(Watch::new(step1.clone(), Box::new(|v| sink(1, v))));\n" +
				"    step1.item.follow(&watch);\n    base.set(source(1));\n}",
			"    base.set(source_string(2));\n"},
		"drive.rs": {"    column0();\n    column1();\n    column2();\n"},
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
			source, sink = "source_string(", "sink_string("
		}
		checkAt(t, files, f.Source, source)
		checkAt(t, files, f.Sink, sink)
	}
	// per lane: 3 columns, 12 methods of 6 computed values, 4 shared methods, 7 item(), the two new, one part function and the
	// driver; 6 types of values and Follower, Observable, Item and Watch
	if c := p.Meta.Counts; c.Functions != 60 || c.Types != 20 || c.Sources != 6 || c.Sinks != 6 {
		t.Errorf("counts %+v", c)
	}
}

// TestRustObservedBuilds builds and runs programs that are not committed and checks their truth: both knobs together over several
// files, and more columns than one part holds in the string lane alone.
func TestRustObservedBuilds(t *testing.T) {
	testtool.Need(t, "rustc")
	for _, o := range []Options{
		{N: 30, PerFile: 7, Knobs: KnobSet{"reads": 2, "chain": 4}},
		{N: 101, Types: "string"},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, rustObservedProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
