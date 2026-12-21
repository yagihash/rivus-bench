package scale

import (
	"strings"
	"testing"
)

// TestRustWideText: n3-min, the int lane: the struct, the functions and one caller, with its sibling slot.
func TestRustWideText(t *testing.T) {
	p := rustWideProgram(t, Options{N: 3, Types: "int", Knobs: MinKnobs("wide")})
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
	sameWideCounts(t, p, wideProgram(t, 12, k))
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

// TestRustWideRebuildFilled: as TestGoWideRebuildFilled; a String is cloned into each filled slot and by each rebuild.
func TestRustWideRebuildFilled(t *testing.T) {
	p := rustWideProgram(t, Options{N: 3, Knobs: KnobSet{"fields": 2, "nest": 1, "hops": 1, "rebuild": 2, "filled": 3}})
	for name, want := range map[string][]string{
		"u0000.rs": {"    let v = source(2);\n    let w = set_2(new_wide(), v);\n    let w = set_3(w, v);\n    let w = set_0(w, v);\n    let w = rebuild0(w);\n    let w = hop0(w);\n    sink(4, get_2(&w));\n    sink(5, get_1(&w));\n",
			"let w = s_set_3(w, v.clone());\n"},
		"wide.rs": {"pub fn rebuild0(w: W0) -> W0 {\n    let w1 = &w.next;\n    let n1 = W1 {\n        a0: w1.a0,\n        a1: w1.a1,\n    };\n    let n0 = W0 {\n        a0: w.a0,\n        a1: w.a1,\n        next: Box::new(n1),\n    };\n    rebuild1(n0)\n}\n",
			"a0: w1.a0.clone(),\n"},
	} {
		for _, s := range want {
			if got := srcText(p, name); !strings.Contains(got, s) {
				t.Errorf("%s does not have %q:\n%s", name, s, got)
			}
		}
	}
}

// TestRustWideSeries: -rebuild or -filled swept alone moves the counts as in Go.
func TestRustWideSeries(t *testing.T) {
	for _, knob := range []string{"rebuild", "filled"} {
		for _, v := range []int{1, 2, 4, 8} {
			k := KnobSet{knob: v}
			sameWideCounts(t, rustWideProgram(t, Options{N: 12, Knobs: k}), wideProgram(t, 12, k))
		}
	}
}
