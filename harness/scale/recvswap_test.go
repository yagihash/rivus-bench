package scale

import (
	"slices"
	"strings"
	"testing"
)

// recvRun runs the program of recvswap by hand-free simulation: nodes hold the set of sources their fields carry (-1 is a constant),
// and it returns the (source, sink) pairs the readout sees. Source ids are counted as the calls make them.
func recvRun(n, d int) map[[2]int]bool {
	type node struct {
		s    int
		l    []int
		kids []*node
	}
	var spine []*node
	for j := 0; j < d+3; j++ {
		spine = append(spine, &node{s: -1, kids: []*node{nil, {s: -1}}})
		if j > 0 {
			spine[j-1].kids[0] = spine[j]
		}
	}
	as, bs := 0, (n+1)/2 // b ids follow the a ids
	for k := 0; k < n; k++ {
		a, b := -1, -1
		if k%2 == 0 {
			a, as = as, as+1
		}
		if k%3 == 0 {
			b, bs = bs, bs+1
		}
		at := spine[k%d]
		for step := 0; step < 3 && at != nil; step++ {
			at.s = a
			at.l = append(at.l, b)
			at = at.kids[0]
		}
	}
	got := map[[2]int]bool{}
	see := func(src, sink int) {
		if src >= 0 {
			got[[2]int{src, sink}] = true
		}
	}
	for j, v := range spine {
		see(v.s, 3*j)
		for _, src := range v.l {
			see(src, 3*j+1)
		}
		see(v.kids[1].s, 3*j+2)
	}
	return got
}

// TestRecvswapRows: at several (N, D) the positives are exactly what the simulated program carries, and every sink, dry ones too, has one
// control that does not flow. Every source has a row; one that would have none takes a second control at the s sink of the first
// node it wrote.
func TestRecvswapRows(t *testing.T) {
	for _, c := range []struct{ n, d int }{{3, 2}, {3, 3}, {12, 2}, {12, 6}, {12, 12}, {50, 7}, {101, 50}} {
		s := shape(t, "recvswap").WithKnobs(KnobSet{"depth": c.d})
		want := recvRun(c.n, c.d)
		got, controls := map[[2]int]bool{}, map[int]int{}
		rows := map[int]int{} // source id -> rows
		for _, r := range s.Rows(c.n, "int") {
			rows[r.SrcID]++
			if r.Flow {
				got[[2]int{r.SrcID, r.SinkID}] = true
				continue
			}
			controls[r.SinkID]++
			if want[[2]int{r.SrcID, r.SinkID}] {
				t.Errorf("n=%d d=%d: control %s flows", c.n, c.d, r.ID)
			}
		}
		if len(got) != len(want) {
			t.Errorf("n=%d d=%d: %d positives, the run has %d", c.n, c.d, len(got), len(want))
		}
		for p := range want {
			if !got[p] {
				t.Errorf("n=%d d=%d: the flow %v is missing", c.n, c.d, p)
			}
		}
		if len(controls) != 3*(c.d+3) {
			t.Errorf("n=%d d=%d: %d sinks have a control", c.n, c.d, len(controls))
		}
		for src := range s.Sources(c.n) {
			if rows[src] == 0 {
				t.Errorf("n=%d d=%d: source %d has no row", c.n, c.d, src)
			}
		}
		extra := 0
		for j, k := range controls {
			extra += k - 1
			if k != 1 && j%3 != 0 {
				t.Errorf("n=%d d=%d sink %d: %d controls", c.n, c.d, j, k)
			}
		}
		// Of 12 calls on 6 nodes, a-sources 1 and 2 (calls 2 and 4) are all overwritten and control no other sink.
		if c.n == 12 && c.d == 6 {
			var own []string
			for _, r := range s.Rows(c.n, "int") {
				if !r.Flow && (r.SrcID == 1 || r.SrcID == 2) {
					own = append(own, r.ID)
				}
			}
			if !slices.Equal(own, []string{"int-1-6", "int-2-12"}) || extra != 2 {
				t.Errorf("n=12 d=6: controls of the killed sources %v, %d extra", own, extra)
			}
		}
		var held []int
		for _, u := range s.Units(c.n) {
			held = append(held, u.Sources...)
		}
		slices.Sort(held)
		if !slices.Equal(held, ints(0, s.Sources(c.n))) {
			t.Errorf("n=%d d=%d: the units hold sources %v", c.n, c.d, held)
		}
	}
}

// TestRecvswapOptions: the range of -depth, its refusal by another shape, -pkgs, the meta keys and the committed programs.
func TestRecvswapOptions(t *testing.T) {
	ok := Options{Lang: "go", Shape: "recvswap", N: 12}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"depth 1", func(o *Options) { o.Knobs = KnobSet{"depth": 1} }, "-depth 1: must be from 2"},
		{"depth above n", func(o *Options) { o.Knobs = KnobSet{"depth": 13} }, "-depth 13: must be from 2 to -n 12"},
		{"depth on chain", func(o *Options) { o.Shape = "chain"; o.Knobs = KnobSet{"depth": 2} }, "only recvswap"},
		{"pkgs", func(o *Options) { o.Pkgs = 2 }, "only chain and dispatch"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	for _, d := range []int{2, 12} {
		o := ok
		o.Knobs = KnobSet{"depth": d}
		if err := o.Validate(); err != nil {
			t.Error(err)
		}
	}

	fake(t, false)
	for _, name := range []string{"recvswap", "chain"} {
		RegisterShape("go", name, func(o Options) (Program, error) { return Program{}, nil })
	}
	for _, c := range []struct {
		knobs KnobSet
		want  string
	}{{nil, `"depth":6,`}, {KnobSet{"depth": 9}, `"depth":9,`}} {
		p, err := Generate(Options{Lang: "go", Shape: "recvswap", N: 12, Knobs: c.knobs, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		if b := string(MetaJSON(p.Meta)); !strings.Contains(b, c.want) || !strings.Contains(b, `"window":3`) {
			t.Errorf("meta %s, want %s", b, c.want)
		}
	}
	p, err := Generate(Options{Lang: "go", Shape: "chain", N: 3, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	if b := string(MetaJSON(p.Meta)); strings.Contains(b, "depth") || strings.Contains(b, "window") {
		t.Errorf("chain meta has recvswap fields: %s", b)
	}
	var dirs []string
	for _, tg := range Committed(repoRoot(t)) {
		if tg.Opts.Shape == "recvswap" {
			dirs = append(dirs, tg.Dir)
		}
	}
	if got := strings.Join(dirs, " "); got != "perf/go/recvswap/n12 perf/go/recvswap/n3" {
		t.Errorf("Committed = %s", got)
	}
}
