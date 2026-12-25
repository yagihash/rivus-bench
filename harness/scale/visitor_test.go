package scale

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// visitorSim is the program of visitor run on sets of source ids.
type visitorSim struct {
	n, kinds int
	switched bool
	sinks    []map[int]bool  // by sink id; nil while not recorded
	ran      map[[2]int]bool // the (visitor, kind) methods that ran
}

// accept is accept of the node of kind k (the leaf at k = kinds) with visitor v and target t.
func (s *visitorSim) accept(t *testing.T, k, v, target int, x map[int]bool) map[int]bool {
	if k == s.kinds {
		return x
	}
	s.ran[[2]int{v, k}] = true
	child := v
	if s.switched {
		child = visitorNext(s.n, v)
	}
	r := s.accept(t, k+1, child, target, x)
	if k != visitorKind(v, s.kinds) || s.switched && target != v {
		return r
	}
	if s.sinks[v] != nil {
		t.Fatalf("N=%d K=%d: visitor %d records twice", s.n, s.kinds, v)
	}
	s.sinks[v], s.sinks[visitorSpare(s.n, v)] = r, map[int]bool{}
	out := map[int]bool{v: true}
	if !visitorDead(v) {
		maps.Copy(out, r)
	}
	return out
}

// visitorRun runs the drivers and returns what each sink records.
func visitorRun(t *testing.T, n, kinds, switched int) []map[int]bool {
	t.Helper()
	s := &visitorSim{n: n, kinds: kinds, switched: switched == 1, sinks: make([]map[int]bool, 2*n+1), ran: map[[2]int]bool{}}
	x := map[int]bool{n: true}
	if s.switched {
		for i := range n {
			s.accept(t, 0, i, -1, map[int]bool{})
		}
	}
	for i := range n {
		start := i
		if s.switched {
			start = visitorStart(i, kinds)
		}
		x = s.accept(t, 0, start, i, x)
	}
	s.sinks[visitorFinal(n)] = x
	if len(s.ran) != n*kinds {
		t.Errorf("N=%d K=%d switch %d: %d of the %d methods run", n, kinds, switched, len(s.ran), n*kinds)
	}
	for j, v := range s.sinks {
		if v == nil {
			t.Fatalf("N=%d K=%d switch %d: sink %d is not recorded", n, kinds, switched, j)
		}
	}
	return s.sinks
}

// TestVisitorRuns: what the program carries is exactly the table, at every -kinds and -switch.
func TestVisitorRuns(t *testing.T) {
	s := shape(t, "visitor")
	for _, n := range []int{3, 12, 40} {
		want := make([]map[int]bool, s.Sinks(n))
		for j := range want {
			want[j] = map[int]bool{}
		}
		for _, r := range s.Reach(n) {
			want[r.Sink][r.Src] = true
		}
		for _, k := range []int{2, 4, 7} {
			for _, sw := range []int{0, 1} {
				for j, got := range visitorRun(t, n, k, sw) {
					if !maps.Equal(got, want[j]) {
						t.Errorf("N=%d K=%d switch %d: sink %d records %v, the table says %v", n, k, sw, j, got, want[j])
					}
				}
			}
		}
	}
}

// TestVisitorRows: CheckPasses accepts the rows against what the simulated runs record, so every source has a row; and the number of
// positive rows and rows of the programs n3, n12 and n3-min.
func TestVisitorRows(t *testing.T) {
	s := shape(t, "visitor")
	for _, c := range []struct {
		name      string
		n         int
		knobs     KnobSet
		pos, rows int
	}{{"n3", 3, nil, 6, 13}, {"n12", 12, nil, 34, 59}, {"n3-min", 3, MinKnobs("visitor"), 6, 13}} {
		o := Options{Shape: "visitor", N: c.n, Knobs: c.knobs}
		sinks := visitorRun(t, c.n, o.knob("kinds"), o.knob("switch"))
		var rows []Flow
		var passes []Pass
		for _, lane := range []string{"int", "string"} {
			r := s.Rows(c.n, lane)
			pos, reaching := 0, []int{}
			for _, row := range r {
				if row.Flow {
					pos++
					reaching = append(reaching, row.SrcID)
				}
			}
			if pos != c.pos || len(r) != c.rows {
				t.Errorf("%s: %d positive rows of %d, want %d of %d", c.name, pos, len(r), c.pos, c.rows)
			}
			slices.Sort(reaching)
			if got := slices.Compact(reaching); !slices.Equal(got, ints(0, s.Sources(c.n))) {
				t.Errorf("%s: the sources with a positive row are %v, want all %d", c.name, got, s.Sources(c.n))
			}
			rows = append(rows, r...)
			for src := range s.Sources(c.n) {
				for val := range 2 {
					p := Pass{Lane: lane, Src: src, Val: val, Sinks: map[string]json.RawMessage{}}
					for sink, from := range sinks {
						v := "0"
						if from[src] {
							v = fmt.Sprint(val + 1)
						}
						p.Sinks[fmt.Sprint(sink)] = json.RawMessage(v)
					}
					passes = append(passes, p)
				}
			}
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, FlowFile), FlowJSONL(rows), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := CheckPasses(dir, passes); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
}

func TestVisitorRefusals(t *testing.T) {
	ok := Options{Lang: "go", Shape: "visitor", N: 12}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"kinds 1", func(o *Options) { o.Knobs = KnobSet{"kinds": 1} }, "-kinds 1: must be from 2 to 64"},
		{"kinds 65", func(o *Options) { o.Knobs = KnobSet{"kinds": 65} }, "-kinds 65: must be from 2 to 64"},
		{"switch 2", func(o *Options) { o.Knobs = KnobSet{"switch": 2} }, "-switch 2: must be from 0 to 1"},
		{"product", func(o *Options) { o.N, o.Knobs = 1563, KnobSet{"kinds": 64} }, "-n times -kinds is 100032, at most 100000"},
		{"product, default kinds", func(o *Options) { o.N = 25001 }, "-n times -kinds is 100004, at most 100000"},
		{"pkgs", func(o *Options) { o.Pkgs = 2 }, "only chain and dispatch"},
		{"kinds on chain", func(o *Options) { o.Shape = "chain"; o.Knobs = KnobSet{"kinds": 2} }, "only visitor takes it"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	ok.N, ok.Knobs = 25000, KnobSet{"switch": 1}
	if err := ok.Validate(); err != nil {
		t.Error(err)
	}
}

// TestVisitorMeta: meta.json always has kinds, has switch only when 1, and the counts follow -kinds.
func TestVisitorMeta(t *testing.T) {
	fake(t, false)
	RegisterShape("go", "visitor", func(o Options) (Program, error) { return Program{}, nil })
	for _, c := range []struct {
		knobs         KnobSet
		want, without []string
	}{
		{nil, []string{`"kinds":4,`}, []string{`"switch"`}},
		{KnobSet{"kinds": 16, "switch": 1}, []string{`"kinds":16,`, `"switch":1,`}, nil},
	} {
		p, err := Generate(Options{Lang: "go", Shape: "visitor", N: 12, Knobs: c.knobs, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		b := string(MetaJSON(p.Meta))
		for _, w := range c.want {
			if !strings.Contains(b, w) {
				t.Errorf("%v: meta %s lacks %s", c.knobs, b, w)
			}
		}
		for _, w := range c.without {
			if strings.Contains(b, w) {
				t.Errorf("%v: meta %s has %s", c.knobs, b, w)
			}
		}
	}
	for k, want := range map[int]int{4: 53, 16: 209} {
		if got := visitor(KnobSet{"kinds": k}).Functions(12); got != want {
			t.Errorf("-kinds %d: %d functions, want %d", k, got, want)
		}
	}
}
