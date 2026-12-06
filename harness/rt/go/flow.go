package rt

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The value-flow check (§4): the variants of a row are explored once per source value, and
// the sink records what it receives in the run. The harness decides what the traces mean.

var (
	sourceValue = -1
	sinks       []int
	stringSinks []string
)

// Source is the source of the value-flow variants: the value of the current pass of the
// check (-1 outside it). The driver of a fixture offers it to the variants as source().
func Source() int { return sourceValue }

// Sink records what the sink of a variant receives in the current run. The driver offers it as sink().
func Sink(v int) {
	mu.Lock()
	defer mu.Unlock()
	sinks = append(sinks, v)
}

// SourceString is the string form of Source (DESIGN.md §4.3): "src" and the decimal of the
// source value of the current pass ("src-1" outside the check), so that it changes with it.
func SourceString() string { return "src" + strconv.Itoa(sourceValue) }

// SinkString records the string the sink of a string variant receives in the current run.
// It is kept apart from Sink, so the int traces do not change.
func SinkString(v string) {
	mu.Lock()
	defer mu.Unlock()
	stringSinks = append(stringSinks, v)
}

// ParseSources parses the "-flows" value, "-1,6,-37".
func ParseSources(s string) ([]int, error) {
	var out []int
	for _, p := range strings.Split(s, ",") {
		v, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("rt: bad source value %q in %q", p, s)
		}
		out = append(out, v)
	}
	return out, nil
}

// RunFlows explores every variant once per source value and returns, per variant and
// source value, the sink traces of its runs (one list of the values the sink received per
// run, in the order of the decision sequences), the shape of truth.FlowObs.
func RunFlows(variants map[string]func(), sources []int) (map[string][][][]int, error) {
	var names []string
	for n := range variants {
		names = append(names, n)
	}
	sort.Strings(names)
	out := map[string][][][]int{}
	for _, n := range names {
		var per [][][]int
		for _, v := range sources {
			sourceValue = v
			runs, err := Explore(variants[n])
			if err != nil {
				return nil, fmt.Errorf("%s (source %d): %w", n, v, err)
			}
			traces := [][]int{}
			for _, r := range runs {
				traces = append(traces, r.Sinks)
			}
			per = append(per, traces)
		}
		out[n] = per
	}
	sourceValue = -1
	return out, nil
}
