package axes

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"regexp"
	"sort"
	"strings"
)

// A variant with "sink_in": "decls" is the one exception to "the flow function has its own sink". Its pair functions hold the source call
// only, and the sink is in a function or method of Decls that the flow function reaches (an implementation of an interface, whose method
// passes its argument to the sink). The rules, all of them checked by the take:
//   - the pair function has exactly one source call and no sink call;
//   - each function of the file outside the pair functions has no sink call or exactly one;
//   - of the functions the run of the pair function entered, exactly one has a sink call: that call is the row's sink. The run also decides
//     whether it follows the source (checkRun), so the sink is reached from the pair function and sees the source's value, or does not.
//
// A variant without sink_in is read as before (variantEnds -> tc.ends).

// SinkInDecls is the only value of Variant.SinkIn.
const SinkInDecls = "decls"

// variantEnds is the positions of the source and the sink of the pair function fn of variant v; entered are the callees the run of fn
// saw ("file:line:col name", as the probes give them).
func variantEnds(tc toolchain, v Variant, src []byte, fn string, entered []rt.Call) (source, sink string, err error) {
	if v.SinkIn == "" {
		return tc.ends(src, fn)
	}
	srcs, sinks, err := tc.calls(src, fn)
	if err != nil {
		return "", "", err
	}
	if len(srcs) != 1 || len(sinks) != 0 {
		return "", "", fmt.Errorf("%s has %d source calls and %d sink calls, not one and none (sink_in: decls)", fn, len(srcs), len(sinks))
	}
	sink, err = declSink(src, tc.lang.File, tc.sinkRE, entered)
	return srcs[0], sink, err
}

// probeRE is a probe at the start of a function: `rt.P("fixture.go:9:17 boxInt.get")` (Go), `p('fixture.dart:9:7 Cell.get')` (Dart) and
// `p("fixture.rs:14:8 get")` (Rust). The position is that of the function's name; the name follows it.
var probeRE = regexp.MustCompile(`\b(?:rt\.P|p)\(["']fixture\.[a-z]+:(\d+):(\d+) ([^"']+)["']\)`)

type fnStart struct {
	line int
	key  string // "line:col" of the name, as in a callee
	name string
}

// declSink finds the sink of the function the run entered: see the comment at the top of the file.
func declSink(src []byte, file string, sinkRE *regexp.Regexp, entered []rt.Call) (string, error) {
	lines := strings.Split(string(src), "\n")
	var starts []fnStart
	for _, l := range lines {
		for _, m := range probeRE.FindAllStringSubmatch(l, -1) {
			var line int
			fmt.Sscan(m[1], &line)
			starts = append(starts, fnStart{line, m[1] + ":" + m[2], m[3]})
		}
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i].line < starts[j].line })
	sinksOf := map[string][]string{}
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "//") {
			continue
		}
		for _, m := range sinkRE.FindAllStringIndex(l, -1) {
			at := fmt.Sprintf("%s:%d:%d", file, i+1, m[0]+1)
			k := -1
			for j, s := range starts {
				if s.line <= i+1 {
					k = j
				}
			}
			switch {
			case k < 0:
				return "", fmt.Errorf("the sink call at %s is in no function", at)
			case strings.HasPrefix(starts[k].name, "flow_") || strings.HasPrefix(starts[k].name, "ctrl_"):
				return "", fmt.Errorf("the sink call at %s is in %s: the sink of a sink_in: decls variant is in a decl'd function", at, starts[k].name)
			}
			sinksOf[starts[k].key] = append(sinksOf[starts[k].key], at)
		}
	}
	for k, at := range sinksOf {
		if len(at) != 1 {
			return "", fmt.Errorf("the function at %s has %d sink calls, not one", k, len(at))
		}
	}
	var hit []string
	seen := map[string]bool{}
	for _, c := range entered {
		m := strings.SplitN(c.Callee, " ", 2)
		_, pos, ok := strings.Cut(m[0], ":")
		if !ok || seen[pos] || sinksOf[pos] == nil {
			continue
		}
		seen[pos] = true
		hit = append(hit, sinksOf[pos][0])
	}
	if len(hit) != 1 {
		return "", fmt.Errorf("the run reached %d functions with a sink call (%v), not one", len(hit), hit)
	}
	return hit[0], nil
}
