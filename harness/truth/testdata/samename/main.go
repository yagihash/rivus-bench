// The driver of the fixture of TestGoSharedLine: the calls of the runs of fixture() or chain().
package main

import (
	"encoding/json"
	"fmt"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func main() {
	f := fixture
	if len(os.Args) > 1 {
		f = chain
	}
	runs, err := rt.Explore(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var calls []rt.Call
	for _, r := range runs {
		calls = append(calls, r.Calls...)
	}
	b, _ := json.Marshal(calls)
	fmt.Println(string(b))
}
