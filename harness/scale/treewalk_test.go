package scale

import (
	"slices"
	"strings"
	"testing"
)

// treeRun simulates the program of treewalk: N parts that refer to their children and parent, and one walk from part 0 whose value
// is the set of sources it carries. Source ids are counted in kind order, as the kinds that call source. It returns the (source,
// sink) pairs the sinks record, and the dead kinds.
func treeRun(n int) (got map[[2]int]bool, dead []int) {
	type part struct {
		id, src int // src is the source the walk adds, -1 for a constant
		dead    bool
		done    bool
		refs    []*part
	}
	parts := make([]*part, n)
	ids := 0
	for i := range parts {
		p := &part{id: i, src: -1, dead: i%10 == 9 || i == n-1}
		if p.dead {
			dead = append(dead, i)
		}
		if p.dead || i%2 == 0 {
			if !p.dead {
				p.src = ids
			}
			ids++
		}
		parts[i] = p
	}
	for i, p := range parts {
		for _, c := range []int{2*i + 1, 2*i + 2} {
			if c < n {
				p.refs = append(p.refs, parts[c])
			}
		}
		if i > 0 {
			p.refs = append(p.refs, parts[(i-1)/2])
		}
	}
	got = map[[2]int]bool{}
	var walk func(p *part, x []int) []int
	walk = func(p *part, x []int) []int {
		if p.done {
			return x
		}
		p.done = true
		if p.src >= 0 {
			x = append(x, p.src)
		}
		if !p.dead {
			for _, src := range x {
				got[[2]int{src, p.id}] = true
			}
		}
		for _, ref := range p.refs {
			x = walk(ref, x)
		}
		return x
	}
	walk(parts[0], nil)
	return got, dead
}

// TestTreewalkRows: at every N the positives are exactly what the simulated program carries, every sink has one control that does
// not flow, the dry sinks are the dead kinds, and every source has a row.
func TestTreewalkRows(t *testing.T) {
	s := shape(t, "treewalk")
	for n := MinN; n <= 300; n++ {
		want, dead := treeRun(n)
		positives, controls, sources := 0, make([]int, n), map[int]bool{}
		reached := make([]bool, n)
		for _, r := range s.Rows(n, "int") {
			sources[r.SrcID] = true
			p := [2]int{r.SrcID, r.SinkID}
			if r.Flow != want[p] {
				t.Fatalf("n=%d: row %s has flow %v", n, r.ID, r.Flow)
			}
			if r.Flow {
				positives++
				reached[r.SinkID] = true
			} else {
				controls[r.SinkID]++
			}
		}
		if positives != len(want) {
			t.Fatalf("n=%d: %d positives, the run has %d", n, positives, len(want))
		}
		var dry []int
		for j := range n {
			if controls[j] != 1 {
				t.Fatalf("n=%d sink %d: %d controls", n, j, controls[j])
			}
			if !reached[j] {
				dry = append(dry, j)
			}
		}
		if !slices.Equal(dry, dead) {
			t.Fatalf("n=%d: dry sinks %v, dead kinds %v", n, dry, dead)
		}
		if len(sources) != s.Sources(n) {
			t.Fatalf("n=%d: %d of %d sources have a row", n, len(sources), s.Sources(n))
		}
	}
	for n, want := range map[int]int{25: 155, 50: 584, 100: 2263, TreewalkMaxN: 224486} {
		if got := len(s.Rows(n, "int")); got != want {
			t.Errorf("n=%d: %d rows per lane, want %d", n, got, want)
		}
	}
}

// TestTreewalkScale: the cap and max_n of every language, -pkgs, and the committed sizes.
func TestTreewalkScale(t *testing.T) {
	fake(t, false)
	for _, lang := range Langs {
		RegisterLang(lang, func(string, Meta) error { return nil })
		RegisterShape(lang, "treewalk", func(o Options) (Program, error) { return Program{}, nil })
		o := Options{Lang: lang, Shape: "treewalk", N: 1000, Root: repoRoot(t)}
		p, err := Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		if p.Meta.MaxN != 1000 {
			t.Errorf("%s: max_n %d", lang, p.Meta.MaxN)
		}
		o.N = 1001
		if _, err := Generate(o); err == nil || !strings.Contains(err.Error(), "from 3 to 1000") {
			t.Errorf("%s n=1001: %v", lang, err)
		}
		o.N, o.Pkgs = 12, 2
		if _, err := Generate(o); err == nil || !strings.Contains(err.Error(), "-pkgs") {
			t.Errorf("%s -pkgs 2: %v", lang, err)
		}
	}
	dirs := map[string][]string{}
	for _, tg := range Committed(repoRoot(t)) {
		if tg.Opts.Shape == "treewalk" {
			dirs[tg.Opts.Lang] = append(dirs[tg.Opts.Lang], tg.Dir)
		}
	}
	for _, lang := range Langs {
		d := "perf/" + lang + "/treewalk/"
		if got, want := strings.Join(dirs[lang], " "), d+"n12 "+d+"n25 "+d+"n3"; got != want {
			t.Errorf("%s: Committed = %s, want %s", lang, got, want)
		}
	}
}
