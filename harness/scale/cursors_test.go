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

// cursorsRun is the program of cursors run on sets of source ids: what each sink records. The cursor of place i yields its source,
// then a literal (the empty set), in every implementation; that the storage of each yields that order is what running the programs
// checks (TestGoCursorsBuilds and check-scale).
func cursorsRun(n int) []map[int]bool {
	sinks := make([]map[int]bool, n)
	for i := range n {
		cursor := []map[int]bool{{i: true}, {}}
		switch cursorsCase(i) {
		case 0:
			sinks[i] = cursor[0]
		case 1:
			sinks[i] = cursor[1]
		default:
			sinks[i] = map[int]bool{}
			for _, v := range cursor {
				maps.Copy(sinks[i], v)
			}
		}
	}
	return sinks
}

// TestCursorsRuns: what the program carries is exactly the table, and at every -impls every implementation is built.
func TestCursorsRuns(t *testing.T) {
	s := shape(t, "cursors")
	for _, n := range []int{3, 12, 40} {
		want := make([]map[int]bool, s.Sinks(n))
		for j := range want {
			want[j] = map[int]bool{}
		}
		for _, r := range s.Reach(n) {
			want[r.Sink][r.Src] = true
		}
		for j, got := range cursorsRun(n) {
			if !maps.Equal(got, want[j]) {
				t.Errorf("N=%d: sink %d records %v, the table says %v", n, j, got, want[j])
			}
		}
		for _, impls := range []int{3, 5, 9} {
			if impls > n {
				continue
			}
			built := map[int]bool{}
			for i := range n {
				built[cursorsImpl(i, impls)] = true
			}
			if len(built) != impls {
				t.Errorf("N=%d I=%d: %d implementations are built", n, impls, len(built))
			}
		}
	}
}

// TestCursorsRows: CheckPasses accepts the rows against what the simulated runs record, so every source has a row; and the number of
// positive rows and rows of the programs n3 and n12.
func TestCursorsRows(t *testing.T) {
	s := shape(t, "cursors")
	for _, c := range []struct {
		name      string
		n         int
		pos, rows int
	}{{"n3", 3, 2, 5}, {"n12", 12, 8, 20}} {
		sinks := cursorsRun(c.n)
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
			for _, src := range slices.Compact(reaching) {
				if cursorsCase(src) == 1 {
					t.Errorf("%s: source %d, which its place skips, has a positive row", c.name, src)
				}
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

// TestCursorsCommitted: impls has its default at its minimum, so there is no n3-min, which would be n3 again.
func TestCursorsCommitted(t *testing.T) {
	var dirs []string
	for _, tg := range Committed(repoRoot(t)) {
		if tg.Opts.Shape == "cursors" && tg.Opts.Lang == "go" {
			dirs = append(dirs, tg.Dir)
		}
	}
	if got := strings.Join(dirs, " "); got != "perf/go/cursors/n12 perf/go/cursors/n12-i9 perf/go/cursors/n3" {
		t.Errorf("Committed = %s", got)
	}
}

func TestCursorsRefusals(t *testing.T) {
	ok := Options{Lang: "go", Shape: "cursors", N: 12}
	for _, c := range []struct {
		name string
		mod  func(*Options)
		want string
	}{
		{"impls 2", func(o *Options) { o.Knobs = KnobSet{"impls": 2} }, "-impls 2: must be from 3 to 9"},
		{"impls 10", func(o *Options) { o.Knobs = KnobSet{"impls": 10} }, "-impls 10: must be from 3 to 9"},
		{"impls above n", func(o *Options) { o.N, o.Knobs = 4, KnobSet{"impls": 5} }, "-impls 5: must be from 3 to -n 4"},
		{"pkgs", func(o *Options) { o.Pkgs = 2 }, "only chain and dispatch"},
		{"impls on chain", func(o *Options) { o.Shape = "chain"; o.Knobs = KnobSet{"impls": 3} }, "only cursors takes it"},
	} {
		o := ok
		c.mod(&o)
		if err := o.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.want)
		}
	}
}

// TestCursorsMeta: meta.json has impls.
func TestCursorsMeta(t *testing.T) {
	fake(t, false)
	RegisterShape("go", "cursors", func(o Options) (Program, error) { return Program{}, nil })
	for impls, knobs := range map[int]KnobSet{3: nil, 9: {"impls": 9}} {
		p, err := Generate(Options{Lang: "go", Shape: "cursors", N: 12, Knobs: knobs, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		if b, want := string(MetaJSON(p.Meta)), fmt.Sprintf(`"impls":%d,`, impls); !strings.Contains(b, want) {
			t.Errorf("meta %s lacks %s", b, want)
		}
	}
}
