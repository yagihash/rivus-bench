package scale

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func shape(t *testing.T, name string) Shape {
	s, ok := ShapeByName(name)
	if !ok {
		t.Fatalf("no shape %s", name)
	}
	return s
}

// TestShapeCounts checks the table at N = 3 and 12: functions, types, sources, sinks and rows (positive + control).
func TestShapeCounts(t *testing.T) {
	type c struct{ f, ty, so, si, pos, ctl int }
	want := map[string]func(n int) c{
		"chain":     func(n int) c { return c{n, 0, 2, n + 2, n + 2, n + 2} },
		"scc":       func(n int) c { return c{n, 0, 2, n + 1, n + 1, n + 1} },
		"callsites": func(n int) c { return c{n + 1, 0, n, n, n, n} },
		"nest":      func(n int) c { return c{2, n + 1, n + 1, n + 1, n + 1, n + 1} },
		"dispatch":  func(n int) c { return c{n, n + 1, n, n, n, n} },
		"closure":   func(n int) c { return c{n + 1, 0, n, n, n, n} },
		// bigdep at the default M: 2 for n3, 6 for n12; half of the units carry the value
		"bigdep": func(n int) c { m := DefaultAPI(n); return c{n + m, FillerTypes(n - m), m, m, flowing(m), m} },
		// wide at the defaults (F=8, D=2, H=4: S=24): C callers, two sinks each, one reached; the sibling slot is a dry sink
		"wide": func(n int) c { return c{n + 2*24 + 4 + 1, 3, n, 2 * n, n, 2 * n} },
		// wrap at the default L=4: N handlers, every third reached; one control per sink
		"wrap": func(n int) c { return c{3*4 + 1 + 2*n, 1, n, n, (n + 2) / 3, n} },
		// recvswap at the default D = max(2, N/2): 3 sinks per spine node of D+3, and at n=12 one more control for each of the two
		// killed a-sources; see TestRecvswapRows for the positives
		"recvswap": func(n int) c {
			d, pos := DefaultDepth(n), map[int]int{3: 6, 12: 15}[n]
			return c{3, 1, (n+1)/2 + (n+2)/3, 3 * (d + 3), pos, 3*(d+3) + map[int]int{12: 2}[n]}
		},
		// treewalk: N kinds with three functions each; a source in the even kinds and in the dead last one (N=12 also has dead
		// kind 9); see TestTreewalkRows for the positives
		"treewalk": func(n int) c {
			return c{3 * n, n + 1, map[int]int{3: 2, 12: 8}[n], n, map[int]int{3: 2, 12: 29}[n], n}
		},
		// ctxscc at the default F=8: N functions and the loop helper, 9 sources, 10 sinks; see ctxscc_test.go
		"ctxscc": func(n int) c { return c{n + 1, 1, 9, 10, 34, 10} },
		// hooks: N factories and four methods, the hub and N object types; N+2 sources; see hooks_test.go
		"hooks": func(n int) c { return c{n + 4, n + 1, n + 2, 2 * n, n, 2 * n} },
		// recclosure: a unit, a read and a type per copy; two sources per copy, of which one reaches; see recclosure_test.go
		"recclosure": func(n int) c { return c{2 * n, n, 2 * n, n, n, n} },
		// twice: f0..fn and the entry u0; source 0 reaches the sink and source 1 is its control; see twice_test.go
		"twice": func(n int) c { return c{n + 2, 0, 2, 1, 1, 1} },
		// wrapdep: wrap0..wrapN and the entry u0; source 0 reaches sink 0, and sink 1 (the constant) is its control; see wrapdep_test.go
		"wrapdep": func(n int) c { return c{n + 2, 0, 1, 2, 1, 1} },
		// tables: 2F+8 functions per table with F=4 (16n), 4 of the runtime, H=2 hooks and 5 of the application; five types per table
		"tables": func(n int) c { return c{16*n + 11, 5*n + 13, 4, 3, 3, 3} },
		// adapters: a transact per class, logged, build and u0; the interface and the classes; see adapters_test.go
		"adapters": func(n int) c { return c{n + 3, n + 1, 3, 2, 2, 2} },
		// funnel: a function per call site, run and one level at the default; the sources of sites 0, 1 and N-1; see funnel_test.go
		"funnel": func(n int) c { return c{n + 2, 0, 3, 2, 2, 2} },
		// visitor at K=4: the 4N visit methods and five accept; N+1 sources and 2N+1 sinks, of which the N spare ones are dry; see
		// visitor_test.go for the positives
		"visitor": func(n int) c {
			return c{4*n + 5, n + 7, n + 1, 2*n + 1, map[int]int{3: 6, 12: 34}[n], 2*n + 1}
		},
		// tostring at P=8 and M=2: N methods, 8 places and N buckets; N spare sinks and one per quiet class; see tostring_test.go
		"tostring": func(n int) c {
			return c{2*n + 8, n, n, n + (n+4)/6, map[int]int{3: 4, 12: 16}[n], map[int]int{3: 4, 12: 14}[n]}
		},
		// cursors at I=3: N places and 3*2 methods, the interface, 3 implementations and a node; a case 1 place (i%3) skips its
		// source; see cursors_test.go
		"cursors": func(n int) c { return c{n + 6, 5, n, n, map[int]int{3: 2, 12: 8}[n], map[int]int{3: 3, 12: 12}[n]} },
		// observed at C=1: N columns, 2N methods of computed values and 4 shared ones; see observed_test.go
		"observed": func(n int) c { return c{3*n + 4, n + 3, n, n, n, n} },
		// unwind: a function per level, the builder's constructor, element and cur, and u0; see unwind_test.go
		"unwind": func(n int) c { return c{n + 4, 3, 3, 3, 3, 3} },
	}
	if len(ShapeTables) != len(want) {
		t.Fatalf("%d shapes", len(ShapeTables))
	}
	for _, n := range []int{3, 12} {
		for name, w := range want {
			s := shape(t, name)
			rows := s.Rows(n, "int")
			pos := 0
			for _, r := range rows {
				if r.Flow {
					pos++
				}
			}
			got := c{s.Functions(n), s.Types(n), s.Sources(n), s.Sinks(n), pos, len(rows) - pos}
			if got != w(n) {
				t.Errorf("%s n=%d: got %+v want %+v", name, n, got, w(n))
			}
		}
	}
}

func TestControlRule(t *testing.T) {
	for _, s := range ShapeTables {
		for _, n := range []int{3, 12} {
			ns := s.Sources(n)
			reach := map[[2]int]bool{}
			lowest := map[int]int{}
			for _, r := range s.Reach(n) {
				reach[[2]int{r.Src, r.Sink}] = true
				if l, ok := lowest[r.Sink]; !ok || r.Src < l {
					lowest[r.Sink] = r.Src
				}
			}
			rows := s.Rows(n, "string")
			held := map[int]int{} // source id -> rows
			for _, r := range rows {
				held[r.SrcID]++
			}
			controlled, first := map[int]bool{}, map[int]bool{} // sink ids
			for _, r := range rows {
				if _, reached := lowest[r.SinkID]; r.Flow || r.Implicit || !reached { // a dry sink: TestBigdepRows
					continue
				}
				if reach[[2]int{r.SrcID, r.SinkID}] {
					t.Errorf("%s: control %s flows", s.Name, r.ID)
				}
				controlled[r.SinkID] = true
				// the first control: every source strictly between the lowest reaching one and it (cyclically) reaches the sink
				isFirst := true
				for k := 1; (lowest[r.SinkID]+k)%ns != r.SrcID; k++ {
					if !reach[[2]int{(lowest[r.SinkID] + k) % ns, r.SinkID}] {
						isFirst = false
						break
					}
				}
				if isFirst {
					first[r.SinkID] = true
					continue
				}
				// the only other control: the one a source with no other row takes at its own sink (TestRecvswapRows)
				if s.OwnSink == nil || held[r.SrcID] != 1 || r.SinkID != s.OwnSink(n, r.SrcID) {
					t.Errorf("%s n=%d sink %d: control %d is not the first", s.Name, n, r.SinkID, r.SrcID)
				}
			}
			for j := range controlled {
				if !first[j] {
					t.Errorf("%s n=%d sink %d: no control from the first source that does not reach it", s.Name, n, j)
				}
			}
		}
	}
	// the cyclic wrap: sink N of chain is reached by source 1, its control is source 0
	for _, r := range shape(t, "chain").Rows(3, "int") {
		if r.SinkID == 3 && !r.Flow && r.SrcID != 0 {
			t.Errorf("chain control of sink 3 = source %d", r.SrcID)
		}
	}
	for _, r := range shape(t, "nest").Rows(3, "int") {
		if !r.Flow && r.SrcID != (r.SinkID+1)%4 {
			t.Errorf("nest control %s", r.ID)
		}
	}
}

func TestRowIDsUnique(t *testing.T) {
	for _, s := range ShapeTables {
		for _, n := range []int{3, 12} {
			seen := map[string]bool{}
			for _, lane := range []string{"int", "string"} {
				for _, r := range s.Rows(n, lane) {
					if seen[r.ID] {
						t.Errorf("%s n=%d: duplicate id %s", s.Name, n, r.ID)
					}
					seen[r.ID] = true
					if r.Type != lane {
						t.Errorf("%s: type %s in lane %s", s.Name, r.Type, lane)
					}
				}
			}
		}
	}
}

func reachOf(s Shape, n, src int) (all, implicit []int) {
	for _, r := range s.Reach(n) {
		if r.Src == src {
			all = append(all, r.Sink)
			if r.Implicit {
				implicit = append(implicit, r.Sink)
			}
		}
	}
	sort.Ints(all)
	return
}

// TestReach writes out which sinks each shape reaches.
func TestReach(t *testing.T) {
	for _, n := range []int{3, 12} {
		all, imp := reachOf(shape(t, "chain"), n, 0)
		if !reflect.DeepEqual(all, append(ints(0, n), n+1)) || !reflect.DeepEqual(imp, []int{n + 1}) {
			t.Errorf("chain source 0 at %d: %v implicit %v", n, all, imp)
		}
		if all, _ := reachOf(shape(t, "chain"), n, 1); !reflect.DeepEqual(all, []int{n}) {
			t.Errorf("chain source 1: %v", all)
		}
		// sink N is the last function's second parameter: not in source 0's list
		if all, _ := reachOf(shape(t, "chain"), n, 0); contains(all, n) {
			t.Errorf("chain source 0 reaches sink %d", n)
		}
		if all, _ := reachOf(shape(t, "scc"), n, 0); !reflect.DeepEqual(all, ints(0, n+1)) {
			t.Errorf("scc source 0: %v", all)
		}
		if all, _ := reachOf(shape(t, "scc"), n, 1); len(all) != 0 {
			t.Errorf("scc source 1: %v", all)
		}
		for _, name := range []string{"callsites", "nest", "dispatch", "closure"} {
			s := shape(t, name)
			for i := 0; i < s.Sources(n); i++ {
				if all, imp := reachOf(s, n, i); !reflect.DeepEqual(all, []int{i}) || imp != nil {
					t.Errorf("%s n=%d source %d: %v", name, n, i, all)
				}
			}
		}
	}
	// only chain has an implicit row
	for _, s := range ShapeTables {
		for _, r := range s.Rows(3, "int") {
			if r.Implicit && s.Name != "chain" {
				t.Errorf("%s has an implicit row", s.Name)
			}
		}
	}
}

func contains(a []int, v int) bool {
	for _, x := range a {
		if x == v {
			return true
		}
	}
	return false
}

// A table whose sink has no reaching source has no control to pick: Rows panics instead of choosing source 0 unnoticed.
func TestRowsPanicsOnUnreachedSink(t *testing.T) {
	bad := Shape{Name: "bad", Sources: fixed(2), Sinks: fixed(2), Reach: func(int) []Reach { return []Reach{{Src: 0, Sink: 0}} }}
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "no source reaches sink 1") {
			t.Errorf("recovered %v", r)
		}
	}()
	bad.Rows(3, "int")
}

func TestRowsPanicsOnReachOutsideTable(t *testing.T) {
	bad := Shape{Name: "bad", Sources: fixed(1), Sinks: fixed(1), Reach: func(int) []Reach { return []Reach{{Src: 0, Sink: 1}} }}
	defer func() {
		if r := recover(); r == nil {
			t.Error("no panic")
		}
	}()
	bad.Rows(3, "int")
}

func flowing(m int) (k int) {
	for i := 0; i < m; i++ {
		if APIKinds[i%len(APIKinds)].Flows {
			k++
		}
	}
	return
}

// TestBigdepRows: one control per sink, the positives are the flowing kinds, and a dry sink's control is its own unit's source.
func TestBigdepRows(t *testing.T) {
	for _, m := range []int{2, 6, 24, 25} {
		n := 100
		s := shape(t, "bigdep").WithAPI(m)
		rows := s.Rows(n, "int")
		pos, ctl := map[int]bool{}, map[int]int{}
		for _, r := range rows {
			if r.Flow {
				pos[r.SinkID] = true
				if r.SrcID != r.SinkID {
					t.Errorf("M=%d: positive %s is off the diagonal", m, r.ID)
				}
			} else {
				ctl[r.SinkID]++
			}
		}
		for j := 0; j < m; j++ {
			if ctl[j] != 1 {
				t.Errorf("M=%d sink %d: %d controls", m, j, ctl[j])
			}
			if pos[j] != APIKinds[j%6].Flows {
				t.Errorf("M=%d sink %d: positive %v", m, j, pos[j])
			}
		}
		if len(pos) != flowing(m) || len(ctl) != m {
			t.Errorf("M=%d: %d positives, %d controls", m, len(pos), len(ctl))
		}
		// the 3/3 split of every full cycle of 6
		if m%6 == 0 && flowing(m)*2 != m {
			t.Errorf("M=%d: %d flowing", m, flowing(m))
		}
		for _, r := range rows {
			if !r.Flow && !pos[r.SinkID] && r.SrcID != r.SinkID {
				t.Errorf("M=%d: dry control %s is not its unit's source", m, r.ID)
			}
		}
		if s.Sources(n) != m || s.Sinks(n) != m || s.Functions(n) != n+m {
			t.Errorf("M=%d: counts", m)
		}
	}
	if DefaultAPI(3) != 2 || DefaultAPI(12) != 6 || DefaultAPI(100) != 24 || DefaultAPI(50000) != 24 {
		t.Error("DefaultAPI")
	}
}

// A dry sink of a unit with no source takes source 0 as its control.
func TestDrySinkOfUnitWithoutSource(t *testing.T) {
	s := Shape{Name: "dry", Sources: fixed(2), Sinks: fixed(2),
		Units: func(int) []Unit { return []Unit{{Sources: []int{1}, Sinks: []int{0}}, {Sinks: []int{1}}} },
		Reach: func(int) []Reach { return nil }}
	var got [2]int
	for _, r := range s.Rows(3, "int") {
		got[r.SinkID] = r.SrcID
	}
	if got != [2]int{1, 0} {
		t.Errorf("controls %v", got)
	}
}

// Rows of a shape with dry sinks is linear in N: a quadratic one takes minutes at this size.
func TestRowsLinearWithDrySinks(t *testing.T) {
	s, _ := ShapeByName("wrap")
	start := time.Now()
	rows := s.Rows(100000, "int")
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("Rows(100000) took %v", d)
	}
	if len(rows) == 0 {
		t.Error("no rows")
	}
}

// legacyRows is Shape.Rows before the dry-sink rule; the six old shapes must give the same rows.
func legacyRows(s Shape, n int, lane string) []Flow {
	reaches := map[[2]int]bool{}
	lowest := make([]int, s.Sinks(n))
	for j := range lowest {
		lowest[j] = -1
	}
	var rows []Flow
	for _, r := range s.Reach(n) {
		reaches[[2]int{r.Src, r.Sink}] = true
		if lowest[r.Sink] < 0 || r.Src < lowest[r.Sink] {
			lowest[r.Sink] = r.Src
		}
		rows = append(rows, row(lane, r.Src, r.Sink, true, r.Implicit))
	}
	for j, lo := range lowest {
		for k := 1; k < s.Sources(n); k++ {
			if c := (lo + k) % s.Sources(n); !reaches[[2]int{c, j}] {
				rows = append(rows, row(lane, c, j, false, false))
				break
			}
		}
	}
	return rows
}

func TestOldShapesRowsUnchanged(t *testing.T) {
	for _, s := range ShapeTables {
		if s.Name == "bigdep" || s.Name == "wide" || s.Name == "wrap" || s.Name == "recvswap" || s.Name == "treewalk" || s.Name == "ctxscc" || s.Name == "hooks" || s.Name == "wrapdep" || s.Name == "visitor" || s.Name == "tostring" || s.Name == "cursors" { // shapes with dry sinks came later
			continue
		}
		for _, n := range []int{3, 12, 50} {
			for _, lane := range []string{"int", "string"} {
				if got, want := s.Rows(n, lane), legacyRows(s, n, lane); !reflect.DeepEqual(got, want) {
					t.Errorf("%s n=%d %s: rows changed", s.Name, n, lane)
				}
			}
		}
	}
}

func TestBigdepFamilies(t *testing.T) {
	if FillerTypes(0) != 0 || FillerTypes(8) != 2 || FillerTypes(9) != 4 || FillerTypes(32) != 6 {
		t.Error("FillerTypes")
	}
	if len(APIKinds) != 6 || flowing(6) != 3 {
		t.Error("APIKinds")
	}
}
