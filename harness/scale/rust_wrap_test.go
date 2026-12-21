package scale

import (
	"slices"
	"strings"
	"testing"
)

func rustWrapProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "wrap", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustWrapText: a handler and its unit, and the cut chain has drop at level L/2 and passes the empty request on.
func TestRustWrapText(t *testing.T) {
	p := rustWrapProgram(t, Options{N: 3, Knobs: KnobSet{"levels": 1}})
	for name, wants := range map[string][]string{
		"u0000.rs": {
			"pub fn h2(r: i64) {\n    sink(2, r);\n}\n\npub fn u2() {\n    cbuild0(Box::new(h2))(source(2));\n}\n",
			"pub fn s_h1(_: String) {\n    sink_string(1, \"a\");\n}\n\npub fn s_u1() {\n    s_build0(Box::new(s_h1))(source_string(1));\n}\n",
			"sink_string(0, &r);",
		},
		"wrap.rs": {
			"pub type Handler = Box<dyn Fn(i64)>;",
			"pub fn drop(next: Handler) -> Handler {\n    Box::new(move |_: i64| {\n        next(0);\n    })\n}",
			"pub fn build0(h: Handler) -> Handler { wrap0(h) }",
			"pub fn cbuild0(h: Handler) -> Handler { drop(h) }",
			"next(String::new());",
		},
		"main.rs": {"mod u0000;\nmod wrap;\n"},
	} {
		for _, want := range wants {
			if got := srcText(p, name); !strings.Contains(got, want) {
				t.Errorf("%s does not have %q:\n%s", name, want, got)
			}
		}
	}
}

// TestRustWrapSeries: -levels swept alone moves the counts, and the rows are those of the Go program.
func TestRustWrapSeries(t *testing.T) {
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
		r, g := rustWrapProgram(t, Options{N: 12, PerFile: 5, Knobs: k}), wrapProgram(t, 12, k)
		rc, gc := r.Meta.Counts, g.Meta.Counts
		if rc.Functions != gc.Functions || rc.Types != gc.Types || rc.Sources != gc.Sources || rc.Sinks != gc.Sinks || rc.Rows != gc.Rows || r.Meta.Levels != l {
			t.Errorf("-levels %d: counts %+v (levels %d), Go %+v", l, rc, r.Meta.Levels, gc)
		}
		if !slices.Equal(ids(r), ids(g)) {
			t.Errorf("-levels %d: rows differ from Go", l)
		}
	}
}
