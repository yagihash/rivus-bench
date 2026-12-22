package scale

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// passes makes the passes of one lane and source: each map is the sinks one pass recorded.
func passes(lane string, src int, recs ...map[string]int) []Pass {
	var ps []Pass
	for v, rec := range recs {
		p := Pass{Lane: lane, Src: src, Val: v, Sinks: map[string]json.RawMessage{}}
		for k, x := range rec {
			b, _ := json.Marshal(x)
			p.Sinks[k] = b
		}
		ps = append(ps, p)
	}
	return ps
}

func rowsDir(t *testing.T, rows ...Flow) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, FlowFile), FlowJSONL(rows), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestCheckPasses is the rule without any toolchain: source 0 reaches sink 0 (positive), sink 1 is its control; source 1 reaches
// sink 1 and sink 0 is its control.
func TestCheckPasses(t *testing.T) {
	rows := []Flow{
		{ID: "int-0-0", Flow: true, Type: "int"}, {ID: "int-1-0", Type: "int"},
		{ID: "int-1-1", Flow: true, Type: "int"}, {ID: "int-0-1", Type: "int"},
	}
	good := append(passes("int", 0, map[string]int{"0": 1, "1": 5}, map[string]int{"0": 2, "1": 5}),
		passes("int", 1, map[string]int{"0": 5, "1": 1}, map[string]int{"0": 5, "1": 2})...)
	for _, c := range []struct {
		name   string
		rows   []Flow
		passes []Pass
		want   string // "" for a pass
	}{
		{"as the truth says", rows, good, ""},
		{"a missing row", []Flow{rows[1], rows[2], rows[3]}, good, "source 0 changes sink 0, which has no positive row (a missing row)"},
		{"a control row changed", rows, append(passes("int", 0, map[string]int{"0": 1, "1": 5}, map[string]int{"0": 2, "1": 6}), good[2:]...), "control row int-0-1: source 0 changes sink 1"},
		{"a positive sink not reached in any pass", rows, append(passes("int", 0, map[string]int{"1": 5}, map[string]int{"1": 5}), good[2:]...), "positive row int-0-0 is not observed"},
		{"a source that was not run", rows, good[:2], "row int-1-0: source 1 was not run"},
		{"a sink with no row", rows[:2], good[:2], "sink 1 has no row"},
		{"a sink id with a leading zero", rows, passes("int", 0, map[string]int{"04": 1}), `sink id "04"`},
		{"a sink id with a plus sign", rows, passes("int", 0, map[string]int{"+1": 1}), `sink id "+1"`},
	} {
		err := CheckPasses(rowsDir(t, c.rows...), c.passes)
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: error %v, want %q", c.name, err, c.want)
		}
	}
}

// TestCheckPassesReportsAll is the whole report of one pass list with several faults at once: a missing row, extra flows (one to a
// sink with no row), a sink that only some passes reach, and a changed control.
func TestCheckPassesReportsAll(t *testing.T) {
	dir := rowsDir(t,
		Flow{ID: "int-0-1", Type: "int"}, Flow{ID: "int-0-2", Flow: true, Type: "int"},
		Flow{ID: "int-0-3", Flow: true, Type: "int"}, Flow{ID: "int-0-4", Type: "int"},
		Flow{ID: "int-1-0", Type: "int"},
	)
	ps := passes("int", 0,
		map[string]int{"0": 1, "1": 5, "2": 7, "4": 3, "9": 1},
		map[string]int{"0": 2, "1": 6, "2": 7},
	)
	want := `the truth and the run differ:
  control row int-0-1: source 0 changes sink 1
  control row int-0-4: source 0 changes sink 4
  int: positive row int-0-2 is not observed in a run
  int: positive row int-0-3 is not observed in a run
  int: sink 9 has no row
  int: source 0 changes sink 0, which has no positive row (a missing row)
  int: source 0 changes sink 1, which has no positive row (a missing row)
  int: source 0 changes sink 4, which has no positive row (a missing row)
  int: source 0 changes sink 9, which has no positive row (a missing row)
  row int-1-0: source 1 was not run`
	if err := CheckPasses(dir, ps); err == nil || err.Error() != want {
		t.Errorf("error %v, want %q", err, want)
	}
}
