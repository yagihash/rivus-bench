package scale

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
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
			for _, r := range s.Rows(n, "string") {
				if r.Flow || r.Implicit {
					continue
				}
				// every source strictly between the lowest reaching one and the control (cyclically) reaches the sink
				for k := 1; (lowest[r.SinkID]+k)%ns != r.SrcID; k++ {
					if !reach[[2]int{(lowest[r.SinkID] + k) % ns, r.SinkID}] {
						t.Fatalf("%s n=%d sink %d: control %d is not the first", s.Name, n, r.SinkID, r.SrcID)
					}
				}
				if reach[[2]int{r.SrcID, r.SinkID}] {
					t.Errorf("%s: control %s flows", s.Name, r.ID)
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
