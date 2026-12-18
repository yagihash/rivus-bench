package rt

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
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
	stringFlows map[string][][][]string
)

// FlowCallsEnv names a file that RunFlows writes the call log of the variants to, as JSON: per variant, the calls the probes saw in
// all its runs for all source values, without repeats, in the order first seen (the combos set). With the
// variable unset nothing is written, so the driver's output and a fixture's text are the same as before.
const FlowCallsEnv = "RIVUS_BENCH_FLOW_CALLS"

// flowOnly is the variants that a restricted run (-flows=SRC:VARIANT, §4.3, or -flows=SRCS:V1,V2,... for the probe pass of the control
// rows) runs, comma-separated; "" runs them all.
var flowOnly string

// init reads the fresh-process form of -flows before the package initialization of the fixture: a package-level
// `var x = source()` is set before main, so the one source value of the process has to be known by then. The
// argument is rewritten to the plain form (-flows=SRC), which the driver parses.
func init() {
	for i, a := range os.Args {
		for _, p := range []string{"-flows=", "--flows="} {
			if v, ok := strings.CutPrefix(a, p); ok && strings.Contains(v, ":") {
				src, name, _ := strings.Cut(v, ":")
				flowOnly = name
				os.Args[i] = p + src
				if n, err := strconv.Atoi(src); err == nil { // one source value: set before the package initialization of the fixture
					sourceValue = n
				}
			}
		}
	}
}

// Source is the source of the value-flow variants: the value of the current pass of the
// check (-1 outside it). The driver of a fixture offers it to the variants as source().
func Source() int { return sourceValue }

// Sink records what the sink of a variant receives in the current run. The driver offers it as sink().
func Sink(v int) {
	mu.Lock()
	defer mu.Unlock()
	sinks = append(sinks, v)
}

// SourceString is the string form of Source (docs/SPEC.md §4): "src" and the decimal of the
// source value of the current pass ("src-1" outside the check), so that it changes with it.
//
// A source value of ProbeBase or more is a probe pass of the stdlib take (docs/SPEC.md §10): SourceString returns the probe string
// ProbeStrings[value-ProbeBase]. The list is the same in the Dart and Rust runtimes (a test of harness/truth compares them).
func SourceString() string {
	if i := sourceValue - ProbeBase; i >= 0 && i < len(ProbeStrings) {
		return ProbeStrings[i]
	}
	if i := sourceValue - HTMLBase; i >= 0 && i < len(HTMLStrings) {
		return HTMLStrings[i]
	}
	return "src" + strconv.Itoa(sourceValue)
}

// ProbeBase is the first source value of a probe string; ProbeStrings are the probe source strings.
const ProbeBase = 1000000

var ProbeStrings = []string{"12345", "-7", "true", "false", "", `{"a":1}`, "aGVsbG8=", "68656c6c6f", "a%20b"}

// HTMLBase is the first source value of the HTML pass of the stdlib take (docs/SPEC.md §10): SourceString returns HTMLStrings[value-HTMLBase],
// a source string with the characters that HTML and XML escape. The list is the same in the Dart and Rust runtimes (a test of harness/truth compares them).
const HTMLBase = 2000000

var HTMLStrings = []string{`<src7>&"'`}

// SinkString records the string the sink of a string variant receives in the current run.
// It is kept apart from Sink, so the int traces do not change.
func SinkString(v string) {
	mu.Lock()
	defer mu.Unlock()
	stringSinks = append(stringSinks, v)
}

// StringFlows is what the last RunFlows recorded with SinkString, in the shape of RunFlows' result
// (docs/SPEC.md §4): per variant that called SinkString in some run, and per source value, the string
// traces of its runs. The driver of a fixture with string variants prints it as "strings".
func StringFlows() map[string][][][]string { return stringFlows }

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
		if flowOnly == "" || slices.Contains(strings.Split(flowOnly, ","), n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	out := map[string][][][]int{}
	stringFlows = map[string][][][]string{}
	callLog := map[string][]Call{}
	for _, n := range names {
		var per [][][]int
		var sper [][][]string
		rec := false
		seen := map[Call]bool{}
		for _, v := range sources {
			sourceValue = v
			runs, err := Explore(variants[n])
			if err != nil {
				return nil, fmt.Errorf("%s (source %d): %w", n, v, err)
			}
			traces, straces := [][]int{}, [][]string{}
			for _, r := range runs {
				for _, c := range r.Calls {
					if !seen[c] {
						seen[c] = true
						callLog[n] = append(callLog[n], c)
					}
				}
				traces = append(traces, r.Sinks)
				straces = append(straces, append([]string{}, r.StringSinks...))
				rec = rec || len(r.StringSinks) > 0
			}
			per = append(per, traces)
			sper = append(sper, straces)
		}
		out[n] = per
		if rec {
			stringFlows[n] = sper
		}
	}
	sourceValue = -1
	if path := os.Getenv(FlowCallsEnv); path != "" {
		b, err := json.Marshal(callLog)
		if err == nil {
			err = os.WriteFile(path, b, 0o644)
		}
		if err != nil {
			return nil, fmt.Errorf("rt: writing the call log: %w", err)
		}
	}
	return out, nil
}
