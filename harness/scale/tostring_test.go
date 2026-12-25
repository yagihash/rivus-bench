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

// tostringRun is the program of tostring run on sets of source ids: what each sink records, for n classes, p places and m classes per
// place. It writes the rule of the buckets itself, apart from tostringPlaces, and fails when a method or a place does not run.
func tostringRun(t *testing.T, n, p, m int) []map[int]bool {
	t.Helper()
	pool := make([]map[int]bool, n)
	for i := range pool {
		pool[i] = map[int]bool{}
		if i%6 != 1 && i%6 != 5 { // class 1 returns a literal, and the field of class 5 was overwritten
			pool[i][i] = true
		}
	}
	ran := map[int]bool{}    // the classes whose method ran
	called := map[int]bool{} // the places
	method := func(i int) map[int]bool {
		ran[i] = true
		return pool[i]
	}
	site := func(q, b int, v map[int]bool) {
		called[q] = true
		for j := range m {
			maps.Copy(v, method((b+j)%n))
		}
	}
	sinks := make([]map[int]bool, n+(n+4)/6)
	for b := range n {
		v := map[int]bool{}
		for q := range p {
			if q%n == b {
				site(q, b, v)
			}
		}
		if b >= p {
			site(b%p, b, v)
		}
		sinks[b] = v
	}
	for i := range n {
		if i%6 == 1 {
			sinks[n+i/6] = method(i)
		}
	}
	if len(ran) != n || len(called) != p {
		t.Errorf("N=%d P=%d M=%d: %d of the %d methods and %d of the %d places run", n, p, m, len(ran), n, len(called), p)
	}
	for j, v := range sinks {
		if v == nil {
			t.Fatalf("N=%d P=%d M=%d: sink %d is not recorded", n, p, m, j)
		}
	}
	return sinks
}

// TestTostringRuns: what the program carries is exactly the table, which -places does not change.
func TestTostringRuns(t *testing.T) {
	for _, n := range []int{3, 12, 40} {
		for _, m := range []int{1, 2, 3} {
			for _, p := range []int{1, n - 1, n, n + 1, 5 * n} {
				s := tostring(KnobSet{"mixed": m, "places": p})
				want := make([]map[int]bool, s.Sinks(n))
				for j := range want {
					want[j] = map[int]bool{}
				}
				for _, r := range s.Reach(n) {
					want[r.Sink][r.Src] = true
				}
				for j, got := range tostringRun(t, n, p, m) {
					if !maps.Equal(got, want[j]) {
						t.Errorf("N=%d P=%d M=%d: sink %d records %v, the table says %v", n, p, m, j, got, want[j])
					}
				}
			}
		}
	}
}

// TestTostringRows: CheckPasses accepts the rows against what the simulated runs record, so every source has a row; and the number of
// positive rows and rows of the programs n3, n12 and n3-min.
func TestTostringRows(t *testing.T) {
	for _, c := range []struct {
		name      string
		n         int
		knobs     KnobSet
		pos, rows int
	}{{"n3", 3, nil, 4, 8}, {"n12", 12, nil, 16, 30}, {"n3-min", 3, MinKnobs("tostring"), 2, 6}} {
		o := Options{Shape: "tostring", N: c.n, Knobs: c.knobs}
		s := tostring(c.knobs)
		sinks := tostringRun(t, c.n, o.knob("places"), o.knob("mixed"))
		var rows []Flow
		var passes []Pass
		for _, lane := range []string{"int", "string"} {
			r := s.Rows(c.n, lane)
			pos, sources := 0, []int{}
			for _, row := range r {
				if row.Flow {
					pos++
				}
				sources = append(sources, row.SrcID)
			}
			if pos != c.pos || len(r) != c.rows {
				t.Errorf("%s: %d positive rows of %d, want %d of %d", c.name, pos, len(r), c.pos, c.rows)
			}
			slices.Sort(sources)
			if got := slices.Compact(sources); !slices.Equal(got, ints(0, s.Sources(c.n))) {
				t.Errorf("%s: the sources with a row are %v, want all %d", c.name, got, s.Sources(c.n))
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

func TestTostringRefusals(t *testing.T) {
	ok := Options{Lang: "go", Shape: "tostring", N: 12}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"mixed 0", func(o *Options) { o.Knobs = KnobSet{"mixed": 0} }, "-mixed 0: must be from 1 to 8"},
		{"mixed 9", func(o *Options) { o.Knobs = KnobSet{"mixed": 9} }, "-mixed 9: must be from 1 to 8"},
		{"mixed above N", func(o *Options) { o.N, o.Knobs = 4, KnobSet{"mixed": 5} }, "-mixed 5: must be from 1 to -n 4"},
		{"places 0", func(o *Options) { o.Knobs = KnobSet{"places": 0} }, "-places 0: must be from 1 to 20000"},
		{"pkgs", func(o *Options) { o.Pkgs = 2 }, "only chain and dispatch"},
		{"mixed on hooks", func(o *Options) { o.Shape = "hooks"; o.Knobs = KnobSet{"mixed": 2} }, "only tostring takes it"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	ok.N, ok.Knobs = 8, KnobSet{"mixed": 8, "places": 20000}
	if err := ok.Validate(); err != nil {
		t.Error(err)
	}
}

// TestTostringMeta: meta.json has places and mixed, and the functions of the table follow -places.
func TestTostringMeta(t *testing.T) {
	fake(t, false)
	RegisterShape("go", "tostring", func(o Options) (Program, error) { return Program{}, nil })
	for _, c := range []struct {
		knobs KnobSet
		want  []string
	}{
		{nil, []string{`"mixed":2,`, `"places":8,`}},
		{KnobSet{"mixed": 3, "places": 100}, []string{`"mixed":3,`, `"places":100,`}},
	} {
		p, err := Generate(Options{Lang: "go", Shape: "tostring", N: 12, Knobs: c.knobs, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		b := string(MetaJSON(p.Meta))
		for _, w := range c.want {
			if !strings.Contains(b, w) {
				t.Errorf("%v: meta %s lacks %s", c.knobs, b, w)
			}
		}
	}
	for p, want := range map[int]int{8: 32, 100: 124} {
		if got := tostring(KnobSet{"places": p}).Functions(12); got != want {
			t.Errorf("-places %d: %d functions, want %d", p, got, want)
		}
	}
}
