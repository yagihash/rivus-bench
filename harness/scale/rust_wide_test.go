package scale

import (
	"strings"
	"testing"
)

// TestRustWideText: n3-min, the int lane: the struct, the functions and one caller, with its sibling slot.
func TestRustWideText(t *testing.T) {
	p := rustWideProgram(t, Options{N: 3, Types: "int", Knobs: MinKnobs("wide", "rust")})
	want := "pub struct W0 {\n    pub a0: i64,\n    pub a1: i64,\n}\n\npub fn new_wide() -> W0 {\n    let w0 = W0 { a0: 0, a1: 0 };\n    w0\n}\n\n" +
		"pub fn set_0(mut w: W0, v: i64) -> W0 {\n    w.a0 = v;\n    w\n}\n\npub fn get_0(w: &W0) -> i64 { w.a0 }\n\n" +
		"pub fn set_1(mut w: W0, v: i64) -> W0 {\n    w.a1 = v;\n    w\n}\n\npub fn get_1(w: &W0) -> i64 { w.a1 }\n\n" +
		"pub fn hop0(w: W0) -> W0 { w }\n"
	if got := srcText(p, "wide.rs"); got != want {
		t.Errorf("wide.rs:\n%s", got)
	}
	caller := "pub fn u1() {\n    let w = set_1(new_wide(), source(1));\n    let w = hop0(w);\n    sink(2, get_1(&w));\n    sink(3, get_0(&w));\n}\n"
	if u := srcText(p, "u0000.rs"); !strings.Contains(u, caller) {
		t.Errorf("u0000.rs:\n%s", u)
	}
	if m := srcText(p, "main.rs"); !strings.Contains(m, "mod u0000;\nmod wide;\n") {
		t.Errorf("main.rs:\n%s", m)
	}
}

// TestRustWideNested: the levels box the next one, a slot path goes down through them, and the counts are those of the Go program.
func TestRustWideNested(t *testing.T) {
	k := KnobSet{"fields": 4, "nest": 2, "hops": 3}
	p := rustWideProgram(t, Options{N: 12, PerFile: 5, Knobs: k})
	w := srcText(p, "wide.rs")
	for _, s := range []string{"    pub next: Box<W1>,\n", "    let w2 = s_W2 { a0: String::new(),", "next: Box::new(w1) };\n",
		"    w.next.next.a3 = v;\n", "pub fn hop0(w: W0) -> W0 { hop1(w) }\n", "-> String { w.a0.clone() }\n"} {
		if !strings.Contains(w, s) {
			t.Errorf("wide.rs lacks %q", s)
		}
	}
	if u := srcText(p, "u0000.rs"); !strings.Contains(u, "sink_string(0, &s_get_0(&w));") {
		t.Errorf("u0000.rs:\n%s", u)
	}
	g := wideProgram(t, 12, k)
	r, c := p.Meta.Counts, g.Meta.Counts
	if r.Functions != c.Functions || r.Types != c.Types || r.Slots != c.Slots || r.Sources != c.Sources || r.Sinks != c.Sinks || r.Rows != c.Rows {
		t.Errorf("counts: rust %+v, go %+v", r, c)
	}
}

func rustWideProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "wide", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
