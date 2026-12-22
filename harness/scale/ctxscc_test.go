package scale

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ctxSet is a set of source ids (F+1 <= 65 of them).
type ctxSet [2]uint64

func (s *ctxSet) add(i int)     { s[i/64] |= 1 << (i % 64) }
func (s ctxSet) has(i int) bool { return s[i/64]&(1<<(i%64)) != 0 }
func (s *ctxSet) addAll(o ctxSet) {
	s[0] |= o[0]
	s[1] |= o[1]
}

// ctxRun simulates the program of ctxscc: the sources go into a0..a(F-1) and w, w is replaced, the ring is run F rounds, and field
// j holds what sink j records. calls counts the calls of the group's functions, the driver's included.
func ctxRun(n, f, k int) (fields []ctxSet, calls int) {
	fields = make([]ctxSet, f+2)
	for i := range f + 1 {
		fields[i].add(i)
	}
	fields[f] = ctxSet{} // w is overwritten by a literal before the ring
	writes := ctxWrites(n, f)
	var fn func(i, left int)
	fn = func(i, left int) {
		calls++
		for _, w := range writes[i] {
			fields[w.To].addAll(fields[w.From])
		}
		if left > 0 {
			fn((i+1)%n, left-1)
			for _, to := range ctxExtraCalls(n, k, i) {
				fn(to, left-n)
			}
		}
	}
	for range f {
		fn(0, n)
	}
	return fields, calls
}

func ctxTable(f int) Shape { return ctxscc(KnobSet{"fields": f}) }

// TestCtxsccRuns: what F rounds of the writes carry is exactly the table, at every F, and more calls into the group change nothing.
func TestCtxsccRuns(t *testing.T) {
	for f := 2; f <= CtxsccMaxFields; f++ {
		s := ctxTable(f)
		for _, n := range []int{3, 12, 70} {
			want := map[Reach]bool{}
			for _, r := range s.Reach(n) {
				want[r] = true
			}
			for _, k := range []int{1, 2, 8} {
				fields, _ := ctxRun(n, f, k)
				for src := range s.Sources(n) {
					for sink := range s.Sinks(n) {
						if got := fields[sink].has(src); got != want[Reach{Src: src, Sink: sink}] {
							t.Fatalf("F=%d N=%d K=%d: source %d at sink %d is %v", f, n, k, src, sink, got)
						}
					}
				}
			}
		}
	}
}

// TestCtxsccCalls: the calls made at run time are linear in N.
func TestCtxsccCalls(t *testing.T) {
	const f = 8
	for _, k := range []int{1, 2, 8} {
		for _, n := range []int{100, 200} {
			want := f * (n + 1) // the ring alone
			if k > 1 {
				want += f * (n - 1) * k // the hub's n-1 calls, and k-1 calls from each of the n-1 others
			}
			if _, got := ctxRun(n, f, k); got != want {
				t.Errorf("K=%d N=%d: %d calls, want %d", k, n, got, want)
			}
		}
	}
}

func TestCtxsccClosureEdges(t *testing.T) {
	for _, n := range []int{3, 12, 70, CtxsccMaxN} {
		for _, c := range []int{0, 1, n / 2, n} {
			got := 0
			for i := range n {
				if ctxClosureEdge(n, c, i) {
					got++
				}
			}
			if got != c {
				t.Errorf("N=%d C=%d: %d closure edges", n, c, got)
			}
		}
	}
}

// TestCtxsccWrites: every function writes, no write is from a field to itself, and every write of the list is made.
func TestCtxsccWrites(t *testing.T) {
	for f := 2; f <= CtxsccMaxFields; f++ {
		for _, n := range []int{3, 12, 70, 200} {
			made := map[ctxWrite]bool{}
			for i, ws := range ctxWrites(n, f) {
				if len(ws) == 0 {
					t.Errorf("F=%d N=%d: function %d writes nothing", f, n, i)
				}
				for _, w := range ws {
					if w.From == w.To {
						t.Errorf("F=%d N=%d: function %d writes field %d to itself", f, n, i, w.From)
					}
					made[w] = true
				}
			}
			for _, w := range ctxWriteList(f) {
				if !made[w] {
					t.Errorf("F=%d N=%d: write %v is not made", f, n, w)
				}
			}
		}
	}
}

// TestCtxsccRows: CheckPasses accepts the rows against what the simulated runs record, so every source has a row; and the number of
// rows at the default and the smallest F.
func TestCtxsccRows(t *testing.T) {
	for f := 2; f <= CtxsccMaxFields; f++ {
		s := ctxTable(f)
		fields, _ := ctxRun(3, f, 1)
		var rows []Flow
		var passes []Pass
		for _, lane := range []string{"int", "string"} {
			rows = append(rows, s.Rows(3, lane)...)
			for src := range s.Sources(3) {
				for val := range 2 {
					p := Pass{Lane: lane, Src: src, Val: val, Sinks: map[string]json.RawMessage{}}
					for sink := range s.Sinks(3) {
						v := "0"
						if fields[sink].has(src) {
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
			t.Fatalf("F=%d: %v", f, err)
		}
	}
	for f, want := range map[int]int{2: 7, 8: 44} {
		if got := len(ctxTable(f).Rows(3, "int")); got != want {
			t.Errorf("F=%d: %d rows per lane, want %d", f, got, want)
		}
	}
	var controls []string
	for _, r := range ctxTable(8).Rows(3, "int") {
		if !r.Flow {
			controls = append(controls, strings.TrimPrefix(r.ID, "int-"))
		}
	}
	slices.Sort(controls)
	if got, want := strings.Join(controls, " "), "0-8 0-9 4-0 4-1 4-2 4-3 5-4 6-5 7-6 8-7"; got != want {
		t.Errorf("controls %s, want %s", got, want)
	}
}

func TestCtxsccRefusals(t *testing.T) {
	ok := Options{Lang: "go", Shape: "ctxscc", N: 12}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"closures on scc", func(o *Options) { o.Shape = "scc"; o.Knobs = KnobSet{"closures": 0} }, "only ctxscc takes it"},
		{"closures above n", func(o *Options) { o.Knobs = KnobSet{"closures": 13} }, "-closures 13: must be from 0 to -n 12"},
		{"closures negative", func(o *Options) { o.Knobs = KnobSet{"closures": -1} }, "-closures -1"},
		{"fields 65", func(o *Options) { o.Knobs = KnobSet{"fields": 65} }, "-fields 65: must be from 2 to 64"},
		{"pkgs", func(o *Options) { o.Pkgs = 2 }, "ctxscc is one cycle"},
		{"n above the cap", func(o *Options) { o.N = 3001 }, "from 3 to 3000"},
		{"calls 0", func(o *Options) { o.Knobs = KnobSet{"calls": 0} }, "-calls 0: must be from 1 to 8"},
		{"calls 9", func(o *Options) { o.Knobs = KnobSet{"calls": 9} }, "-calls 9: must be from 1 to 8"},
		{"calls on scc", func(o *Options) { o.Shape = "scc"; o.Knobs = KnobSet{"calls": 2} }, "only ctxscc takes it"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	for _, o := range []Options{
		{Lang: "go", Shape: "ctxscc", N: CtxsccMaxN, Knobs: KnobSet{"fields": 64, "closures": CtxsccMaxN, "calls": 8}},
		{Lang: "go", Shape: "wide", N: 12, Knobs: KnobSet{"fields": 256}},
	} {
		if err := o.Validate(); err != nil {
			t.Error(err)
		}
	}
}

// TestCtxsccMeta: meta.json always has closures (0 is a value) and fields, and has calls only above 1.
func TestCtxsccMeta(t *testing.T) {
	fake(t, false)
	RegisterShape("go", "ctxscc", func(o Options) (Program, error) { return Program{}, nil })
	for _, c := range []struct {
		knobs         KnobSet
		want, without string
	}{
		{nil, `"closures":6,`, `"calls"`},
		{KnobSet{"closures": 0, "calls": 1}, `"closures":0,`, `"calls"`},
		{KnobSet{"calls": 2, "fields": 4}, `"calls":2,"closures":6,`, `"depth"`},
	} {
		p, err := Generate(Options{Lang: "go", Shape: "ctxscc", N: 12, Knobs: c.knobs, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		b := string(MetaJSON(p.Meta))
		if !strings.Contains(b, c.want) || strings.Contains(b, c.without) || !strings.Contains(b, `"fields":`) || p.Meta.MaxN != CtxsccMaxN {
			t.Errorf("%v: meta %s", c.knobs, b)
		}
	}
}
