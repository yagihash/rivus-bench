package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// then returns a function that runs f and then done, on the goroutine that calls it. The exit hook of f has run before
// done, so what done releases sees the activation of f ended. It stands here, not in fixture.go: a frame of fixture.go
// below f would be taken as the site of its call.
func then(f, done func()) func() {
	return func() {
		f()
		done()
	}
}

// main answers the two ways a take runs a driver: the cfg runs of fixture, and -flows with one variant of that name.
func main() {
	flows := flag.String("flows", "", "")
	flag.Parse()
	var out any
	var err error
	if *flows != "" {
		var o map[string][][][]int
		var vals []int
		if vals, err = rt.ParseSources(*flows); err == nil {
			o, err = rt.RunFlows(map[string]func(){"fixture": fixture}, vals)
		}
		out = map[string]any{"flows": o}
	} else {
		var runs []rt.Run
		runs, err = rt.Explore(fixture)
		var js []map[string]any
		for _, r := range runs {
			var cs []map[string]any
			for _, c := range r.Calls {
				cs = append(cs, map[string]any{"callee": c.Callee, "file": c.File, "line": c.Line})
			}
			js = append(js, map[string]any{"calls": cs, "end": r.End})
		}
		out = map[string]any{"runs": js}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}
