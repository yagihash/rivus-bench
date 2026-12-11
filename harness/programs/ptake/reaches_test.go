package ptake

import (
	"testing"

	"github.com/yagihash/rivus-bench/harness/rt/go/prog"
)

func run(vals ...string) prog.PassRun {
	r := prog.PassRun{Seq: []bool{}, Sinks: []prog.SinkRec{}}
	for _, v := range vals {
		r.Sinks = append(r.Sinks, prog.SinkRec{ID: "k", Val: v})
	}
	return r
}

// A value that arrives tells the values apart in traces of the same length; a count that the value sets (a loop that runs value times
// with a constant sink) changes the traces, but is not the value arriving.
func TestReaches(t *testing.T) {
	for _, c := range []struct {
		name              string
		perVal            [][]prog.PassRun
		changed, explicit bool
	}{
		{"value arrives", [][]prog.PassRun{{run("1")}, {run("2")}, {run("3")}}, true, true},
		{"value arrives in a loop of fixed length", [][]prog.PassRun{{run("1", "2")}, {run("2", "3")}, {run("3", "4")}}, true, true},
		{"count only", [][]prog.PassRun{{run("c")}, {run("c", "c")}, {run("c", "c", "c")}}, true, false},
		{"count of changing values", [][]prog.PassRun{{run("0")}, {run("0", "1")}, {run("0", "1", "2")}}, true, false},
		{"value arrives, a cap cuts one value", [][]prog.PassRun{{run("1")}, {run("2")}, {run("3")}, {run()}}, true, true},
		{"count only, two values share a length", [][]prog.PassRun{{run("c")}, {run("c", "c")}, {run("c")}, {run("c", "c", "c")}}, true, false},
		{"no change", [][]prog.PassRun{{run("c")}, {run("c")}, {run("c")}}, false, false},
	} {
		changed, explicit := reaches(c.perVal, "k")
		if changed != c.changed || explicit != c.explicit {
			t.Errorf("%s: got changed=%v explicit=%v, want %v %v", c.name, changed, explicit, c.changed, c.explicit)
		}
	}
}
