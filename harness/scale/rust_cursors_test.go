package scale

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func rustCursorsProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "cursors", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustCursorsProgram: the trait, the three kinds of places and the driver; every row points at its tokens.
func TestRustCursorsProgram(t *testing.T) {
	p := rustCursorsProgram(t, Options{N: 12, PerFile: 3, Knobs: KnobSet{"impls": 9}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, parts := range map[string][]string{
		"cursors.rs": {"pub trait Cursor {\n    fn advance(&mut self) -> bool;\n    fn current(&self) -> i64;\n}",
			"impl Cursor for C0 {\n    fn advance(&mut self) -> bool {\n        self.pos += 1;\n",
			"    fn current(&self) -> String {\n        self.data[self.pos - 1].clone()\n    }", "pub struct S_Node1 {"},
		"u0000.rs": {"pub fn use0(c: &mut dyn Cursor) {\n    c.advance();\n    sink(0, c.current());\n}",
			"pub fn use1(c: &mut dyn Cursor) {\n    c.advance();\n    c.advance();\n    sink(1, c.current());\n}",
			"pub fn use2(c: &mut dyn Cursor) {\n    let mut acc = 0;\n    while c.advance() {\n        acc += c.current();\n    }\n    sink(2, acc);\n}",
			"    while c.advance() {\n        acc += &c.current();\n    }\n    sink_string(2, &acc);\n"},
		"drive.rs": {"    use0(&mut C0 { data: vec![source(0), 1], pos: 0 });\n",
			"    use9(&mut C1 { cur: None, rest: Some(Box::new(Node1 { val: source(9), next: Some(Box::new(Node1 { val: 1, next: None })) })) });\n",
			"    s_use8(&mut S_C8 { chunks: vec![vec![source_string(8)], vec![\"a\".to_string()]], chunk: 0, off: 0 });\n"},
	} {
		for _, w := range parts {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%.3000s", name, w, files[name])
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
	// per lane: 12 places, 18 methods, one part function and the driver; the trait, 9 implementations and the node
	if c := p.Meta.Counts; c.Functions != 64 || c.Types != 22 || c.Sources != 24 || c.Sinks != 24 {
		t.Errorf("counts %+v", c)
	}
}

// TestRustCursorsBuilds builds and runs programs that are not committed and checks their truth: nine implementations over several
// rounds, in all three cases each, and more places than one part holds.
func TestRustCursorsBuilds(t *testing.T) {
	testtool.Need(t, "rustc")
	for _, o := range []Options{
		{N: 30, PerFile: 7, Knobs: KnobSet{"impls": 9}},
		{N: 101, Types: "string", Knobs: KnobSet{"impls": 5}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, rustCursorsProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
