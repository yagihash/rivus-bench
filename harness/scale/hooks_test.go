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

// hookNode is a level of an object of hooks: val is the written field and spare, which nothing writes, hold -1 or a source id.
type hookNode struct {
	next       *hookNode
	val, spare int
}

func (o *hookNode) deep(d int) *hookNode {
	for range d {
		o = o.next
	}
	return o
}

type hookHub struct{ fs []func(int) }

func (h *hookHub) add(f func(int)) { h.fs = append(h.fs, f) }
func (h *hookHub) fire(i, x int)   { h.fs[i](x) }
func (h *hookHub) swap(a, b int)   { h.fs[a], h.fs[b] = h.fs[b], h.fs[a] }
func (h *hookHub) all(x int) {
	for _, f := range h.fs {
		f(x)
	}
}

// hookRun simulates the program of hooks, whose values are source ids: sinks[j] is the id that sink j records, or -1.
func hookRun(t *testing.T, n, p, q, d int) []int {
	h := &hookHub{}
	vals, objs := make([]int, n), make([]*hookNode, n)
	for i := range n {
		vals[i] = i
		objs[i] = &hookNode{val: -1, spare: -1}
		for range d {
			objs[i] = &hookNode{next: objs[i], val: -1, spare: -1}
		}
		o := objs[i]
		h.add(func(x int) { o.deep(d).val = x })
	}
	calls := hookStir(n, p)
	if len(calls) != p {
		t.Fatalf("N=%d P=%d: %d stirring calls", n, p, len(calls))
	}
	x := n + 1
	for part := range slices.Chunk(calls, q) {
		for _, c := range part {
			switch c.Op {
			case hookSwap:
				h.swap(c.A, c.B)
			case hookFire:
				h.fire(c.A, x)
			case hookAll:
				h.all(x)
			}
		}
	}
	for m := 0; 3*m+1 < n; m += 2 {
		h.swap(3*m, 3*m+1)
	}
	for i := 2; i < n; i += 3 {
		h.fire(i, vals[i])
	}
	h.all(n)
	for i := range n {
		if !hookOverwritten(i) {
			h.fire(i, vals[i])
		}
	}
	sinks := make([]int, 2*n)
	for i := range n {
		sinks[i], sinks[n+i] = objs[i].deep(d).val, objs[i].deep(d).spare
	}
	return sinks
}

// TestHooksRuns: what the program carries is exactly the table, at every -places, -per-func and -nest.
func TestHooksRuns(t *testing.T) {
	s := shape(t, "hooks")
	for _, n := range []int{3, 12, 40} {
		want := make([]int, s.Sinks(n))
		for j := range want {
			want[j] = -1
		}
		for _, r := range s.Reach(n) {
			if want[r.Sink] != -1 {
				t.Fatalf("N=%d: sink %d has two sources in the table", n, r.Sink)
			}
			want[r.Sink] = r.Src
		}
		for _, p := range []int{1, 4, 7, 40} {
			for _, q := range []int{1, 100} {
				for _, d := range []int{0, 3} {
					if got := hookRun(t, n, p, q, d); !slices.Equal(got, want) {
						t.Fatalf("N=%d P=%d Q=%d D=%d: the sinks record %v, the table says %v", n, p, q, d, got, want)
					}
				}
			}
		}
	}
}

func TestHooksStir(t *testing.T) {
	// one full block of N=3, then an incomplete one of three calls of fire
	swap, fire := hookCall{Op: hookSwap, A: 0, B: 1}, hookCall{Op: hookFire, A: 1}
	want := []hookCall{swap, {Op: hookFire}, swap, {Op: hookAll}, fire, fire, fire}
	if got := hookStir(3, 7); !slices.Equal(got, want) {
		t.Errorf("hookStir(3, 7) = %v, want %v", got, want)
	}
}

// TestHooksRows: CheckPasses accepts the rows against what the simulated runs record, so every source has a row; and the number of
// positive rows and rows of the programs n3, n12 and n3-min.
func TestHooksRows(t *testing.T) {
	s := shape(t, "hooks")
	for _, c := range []struct {
		name      string
		n         int
		knobs     KnobSet
		pos, rows int
	}{{"n3", 3, nil, 3, 9}, {"n12", 12, nil, 12, 36}, {"n3-min", 3, MinKnobs("hooks"), 3, 9}} {
		o := Options{Shape: "hooks", N: c.n, Knobs: c.knobs}
		sinks := hookRun(t, c.n, o.knob("places"), o.knob("per-func"), o.knob("nest"))
		var rows []Flow
		var passes []Pass
		for _, lane := range []string{"int", "string"} {
			r := s.Rows(c.n, lane)
			pos := 0
			for _, row := range r {
				if row.Flow {
					pos++
				}
			}
			if pos != c.pos || len(r) != c.rows {
				t.Errorf("%s: %d positive rows of %d, want %d of %d", c.name, pos, len(r), c.pos, c.rows)
			}
			rows = append(rows, r...)
			for src := range s.Sources(c.n) {
				for val := range 2 {
					p := Pass{Lane: lane, Src: src, Val: val, Sinks: map[string]json.RawMessage{}}
					for sink, from := range sinks {
						v := "0"
						if from == src {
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
	// a source that reaches nothing takes its control at OwnSink, which has to be a sink of the program
	for _, n := range []int{3, 12, 40} {
		reaching := map[int]bool{}
		for _, r := range s.Reach(n) {
			reaching[r.Src] = true
		}
		for src := range s.Sources(n) {
			if reaching[src] {
				continue
			}
			if sink := s.OwnSink(n, src); sink < 0 || sink >= s.Sinks(n) {
				t.Errorf("N=%d: source %d takes its control at sink %d of %d", n, src, sink, s.Sinks(n))
			}
		}
	}
}

func TestHooksRefusals(t *testing.T) {
	ok := Options{Lang: "go", Shape: "hooks", N: 12}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"places 0", func(o *Options) { o.Knobs = KnobSet{"places": 0} }, "-places 0: must be from 1 to 20000"},
		{"places 20001", func(o *Options) { o.Knobs = KnobSet{"places": 20001} }, "-places 20001: must be from 1 to 20000"},
		{"per-func 0", func(o *Options) { o.Knobs = KnobSet{"per-func": 0} }, "-per-func 0: must be from 1 to 20000"},
		{"nest 65", func(o *Options) { o.Knobs = KnobSet{"nest": 65} }, "-nest 65: must be from 0 to 64"},
		{"pkgs", func(o *Options) { o.Pkgs = 2 }, "only chain and dispatch"},
		{"places on chain", func(o *Options) { o.Shape = "chain"; o.Knobs = KnobSet{"places": 2} }, "only hooks or tostring takes it"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	ok.Knobs = KnobSet{"places": MaxPlaces, "per-func": MaxPlaces, "nest": 0}
	if err := ok.Validate(); err != nil {
		t.Error(err)
	}
}

// TestHooksNestDefault: -nest is 3 for hooks and stays 2 for wide and the overlap; the help says both.
func TestHooksNestDefault(t *testing.T) {
	for _, c := range []struct {
		o    Options
		want int
	}{
		{Options{Shape: "hooks", N: 3}, 3},
		{Options{Shape: "hooks", N: 3, Knobs: KnobSet{"nest": 0}}, 0},
		{Options{Shape: "wide", N: 3}, 2},
		{Options{Shape: "wrap", WrapArg: "wide", N: 3}, 2},
	} {
		if got := c.o.knob("nest"); got != c.want {
			t.Errorf("%s %v: -nest is %d, want %d", c.o.form(), c.o.Knobs, got, c.want)
		}
	}
	for _, k := range KnobsOf("hooks") {
		if k.Flag == "nest" && !strings.Contains(k.Help(), "default 2, 3 for hooks)") {
			t.Errorf("help of -nest: %s", k.Help())
		}
	}
}

// TestHooksMeta: meta.json always has places and depth (0 is a value), and has per_func only when not 100.
func TestHooksMeta(t *testing.T) {
	fake(t, false)
	RegisterShape("go", "hooks", func(o Options) (Program, error) { return Program{}, nil })
	for _, c := range []struct {
		knobs         KnobSet
		want, without []string
	}{
		{nil, []string{`"depth":3,`, `"places":8,`}, []string{`"per_func"`}},
		{KnobSet{"nest": 0, "per-func": 100}, []string{`"depth":0,`}, []string{`"per_func"`}},
		{KnobSet{"places": 40, "per-func": 1}, []string{`"places":40,`, `"per_func":1,`}, nil},
	} {
		p, err := Generate(Options{Lang: "go", Shape: "hooks", N: 12, Knobs: c.knobs, Root: repoRoot(t)})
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
}
