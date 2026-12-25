package scale

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// The program of observed run on sets of source ids. A value is the set of sources it came from. Like the program, a setter
// returns when the value does not change.
type observedItem struct {
	held      map[int]bool
	followers []func()
}

func (it *observedItem) set(next map[int]bool) {
	if maps.Equal(next, it.held) {
		return
	}
	it.held = next
	for _, f := range it.followers {
		f()
	}
}

// observedRun is what each sink records when the columns run with the given -chain and -reads.
func observedRun(n, chain, reads int) []map[int]bool {
	sinks := make([]map[int]bool, n)
	for i := range n {
		sinks[i] = map[int]bool{}
		base, other := &observedItem{held: map[int]bool{}}, &observedItem{held: map[int]bool{}}
		last := base
		for range chain {
			left, step := last, &observedItem{held: map[int]bool{}}
			refresh := func() {
				v := maps.Clone(left.held)
				if reads == 2 {
					maps.Copy(v, other.held)
				}
				step.set(v)
			}
			refresh() // the first read of the value
			left.followers = append(left.followers, refresh)
			if reads == 2 {
				other.followers = append(other.followers, refresh)
			}
			last = step
		}
		from := last
		last.followers = append(last.followers, func() { maps.Copy(sinks[i], from.held) })
		base.set(map[int]bool{i: true})
	}
	return sinks
}

// TestObservedRuns: what the program carries is exactly the table.
func TestObservedRuns(t *testing.T) {
	s := shape(t, "observed")
	for _, n := range []int{3, 12, 40} {
		want := make([]map[int]bool, s.Sinks(n))
		for j := range want {
			want[j] = map[int]bool{}
		}
		for _, r := range s.Reach(n) {
			want[r.Sink][r.Src] = true
		}
		for _, chain := range []int{1, 8} {
			for _, reads := range []int{1, 2} {
				if got := observedRun(n, chain, reads); !slices.EqualFunc(got, want, maps.Equal) {
					t.Errorf("N=%d C=%d R=%d: the sinks record %v, the table says %v", n, chain, reads, got, want)
				}
			}
		}
	}
}

// TestObservedCommitted: every knob has its default at its minimum, so there is no n3-min.
func TestObservedCommitted(t *testing.T) {
	var dirs []string
	for _, tg := range Committed(repoRoot(t)) {
		if tg.Opts.Shape == "observed" {
			dirs = append(dirs, tg.Dir)
		}
	}
	want := "perf/dart/observed/n12 perf/dart/observed/n3 perf/dart/observed/n3-c8 perf/dart/observed/n3-r2 perf/dart/observed/n6 " +
		"perf/go/observed/n12 perf/go/observed/n3 perf/go/observed/n3-c8 perf/go/observed/n3-r2 perf/go/observed/n6 " +
		"perf/rust/observed/n12 perf/rust/observed/n3 perf/rust/observed/n3-c8 perf/rust/observed/n3-r2 perf/rust/observed/n6"
	if got := strings.Join(dirs, " "); got != want {
		t.Errorf("Committed = %s", got)
	}
}

func TestObservedRefusals(t *testing.T) {
	ok := Options{Lang: "dart", Shape: "observed", N: 12}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"chain 0", func(o *Options) { o.Knobs = KnobSet{"chain": 0} }, "-chain 0: must be from 1 to 100"},
		{"chain 101", func(o *Options) { o.Knobs = KnobSet{"chain": 101} }, "-chain 101: must be from 1 to 100"},
		{"reads 0", func(o *Options) { o.Knobs = KnobSet{"reads": 0} }, "-reads 0: must be from 1 to 2"},
		{"reads 3", func(o *Options) { o.Knobs = KnobSet{"reads": 3} }, "-reads 3: must be from 1 to 2"},
		{"product", func(o *Options) { o.N, o.Knobs = 1001, KnobSet{"chain": 100} },
			"-n 1001 and -chain 100: -n times -chain is 100100, at most 100000"},
		{"pkgs", func(o *Options) { o.Pkgs = 2 }, "only chain and dispatch"},
		{"chain on cursors", func(o *Options) { o.Shape = "cursors"; o.Knobs = KnobSet{"chain": 2} }, "only observed takes it"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
	largest := ok
	largest.N, largest.Knobs = 1000, KnobSet{"chain": 100}
	if err := largest.Validate(); err != nil {
		t.Errorf("-n times -chain at the cap: %v", err)
	}
}

// TestObservedMeta: meta.json has chain and reads.
func TestObservedMeta(t *testing.T) {
	fake(t, false)
	RegisterLang("dart", func(string, Meta) error { return nil })
	RegisterShape("dart", "observed", func(o Options) (Program, error) { return Program{}, nil })
	for want, knobs := range map[[2]int]KnobSet{{1, 1}: nil, {8, 2}: {"chain": 8, "reads": 2}} {
		p, err := Generate(Options{Lang: "dart", Shape: "observed", N: 12, Knobs: knobs, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		b := string(MetaJSON(p.Meta))
		for _, w := range []string{fmt.Sprintf(`"chain":%d,`, want[0]), fmt.Sprintf(`"reads":%d,`, want[1])} {
			if !strings.Contains(b, w) {
				t.Errorf("meta %s lacks %s", b, w)
			}
		}
	}
}
