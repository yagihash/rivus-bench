package scale

import (
	"slices"
	"strings"
	"testing"
)

// TestDartWrapText: a handler and its unit, and the cut chain has drop at level L/2 and passes the empty request on.
func TestDartWrapText(t *testing.T) {
	p := dartShape(t, "wrap", Options{N: 3, Knobs: KnobSet{"levels": 1}})
	for name, wants := range map[string][]string{
		"u0000.dart": {
			"void h2(int r) {\n  sink(2, r);\n}\n\nvoid u2() {\n  cbuild0(h2)(source(2));\n}\n",
			"void s_h1(String r) {\n  sinkString(1, 'a');\n}\n\nvoid s_u1() {\n  s_build0(s_h1)(sourceString(1));\n}\n",
		},
		"wrap.dart": {
			"Handler drop(Handler next) {\n  return (int r) {\n    next(0);\n  };\n}",
			"Handler build0(Handler h) => wrap0(h);",
			"Handler cbuild0(Handler h) => drop(h);",
			"s_Handler s_drop(s_Handler next) {\n  return (String r) {\n    next('');\n  };\n}",
		},
	} {
		for _, want := range wants {
			if got := srcText(p, name); !strings.Contains(got, want) {
				t.Errorf("%s does not have %q:\n%s", name, want, got)
			}
		}
	}
}

// TestDartWrapSeries: -levels swept alone moves the counts, and the rows are those of the Go program.
func TestDartWrapSeries(t *testing.T) {
	ids := func(p Program) (s []string) {
		for _, r := range p.Flows {
			flow := "control"
			if r.Flow {
				flow = "flow"
			}
			s = append(s, r.ID+" "+r.Func+" "+flow)
		}
		return
	}
	for _, l := range []int{1, 5, 10, 20, 40} {
		k := KnobSet{"levels": l}
		d, g := dartShape(t, "wrap", Options{N: 12, PerFile: 5, Knobs: k}), wrapProgram(t, 12, k)
		dc, gc := d.Meta.Counts, g.Meta.Counts
		if dc.Functions != gc.Functions || dc.Types != gc.Types || dc.Sources != gc.Sources || dc.Sinks != gc.Sinks || dc.Rows != gc.Rows || d.Meta.Levels != l {
			t.Errorf("-levels %d: counts %+v (levels %d), Go %+v", l, dc, d.Meta.Levels, gc)
		}
		if !slices.Equal(ids(d), ids(g)) {
			t.Errorf("-levels %d: rows differ from Go", l)
		}
	}
}

// TestDartWrapWideRebuildFilledCheck is the Dart case of TestWrapWideRebuildFilledCheck.
func TestDartWrapWideRebuildFilledCheck(t *testing.T) { checkWrapWideRebuildFilled(t, "dart", "dart") }
