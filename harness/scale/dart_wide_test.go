package scale

import (
	"strings"
	"testing"
)

// TestDartWideText: n3-min, the int lane: the classes and one caller, with its sibling slot.
func TestDartWideText(t *testing.T) {
	p := dartShape(t, "wide", Options{N: 3, Types: "int", Knobs: MinKnobs("wide", "dart")})
	want := "class W0 {\n  int a0 = 0;\n  int a1 = 0;\n}\n\nW0 new_wide() => W0();\n\n" +
		"W0 set_0(W0 w, int v) {\n  w.a0 = v;\n  return w;\n}\n\nint get_0(W0 w) => w.a0;\n\n" +
		"W0 set_1(W0 w, int v) {\n  w.a1 = v;\n  return w;\n}\n\nint get_1(W0 w) => w.a1;\n\nW0 hop0(W0 w) => w;\n"
	if got := srcText(p, "wide.dart"); got != want {
		t.Errorf("wide.dart:\n%s", got)
	}
	caller := "void u1() {\n  var w = set_1(new_wide(), source(1));\n  w = hop0(w);\n  sink(2, get_1(w));\n  sink(3, get_0(w));\n}\n"
	if u := srcText(p, "u0000.dart"); !strings.Contains(u, caller) {
		t.Errorf("u0000.dart:\n%s", u)
	}
}

// TestDartWideNested: the levels hold the next one, a slot path goes down through them, and the counts are those of the Go program.
func TestDartWideNested(t *testing.T) {
	k := KnobSet{"fields": 4, "nest": 2, "hops": 3}
	p := dartShape(t, "wide", Options{N: 12, PerFile: 5, Knobs: k})
	w := srcText(p, "wide.dart")
	for _, s := range []string{"  W1 next = W1();\n", "  s_W2 next = s_W2();\n", "  w.next.next.a3 = v;\n", "W0 hop0(W0 w) => hop1(w);\n", "  String a0 = '';\n"} {
		if !strings.Contains(w, s) {
			t.Errorf("wide.dart lacks %q", s)
		}
	}
	g := wideProgram(t, 12, k)
	d, c := p.Meta.Counts, g.Meta.Counts
	if d.Functions != c.Functions || d.Types != c.Types || d.Slots != c.Slots || d.Sources != c.Sources || d.Sinks != c.Sinks || d.Rows != c.Rows {
		t.Errorf("counts: dart %+v, go %+v", d, c)
	}
}
