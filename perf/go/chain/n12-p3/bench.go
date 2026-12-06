package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"scalebench/bench"
)

type lane struct {
	name    string
	sources int
	run     func()
}

type pass struct {
	Lane  string      `json:"lane"`
	Src   int         `json:"src"`
	Val   int         `json:"val"`
	Sinks map[int]any `json:"sinks"`
}

func main() {
	if len(os.Args) == 1 {
		for _, l := range lanes {
			l.run()
		}
		return
	}
	if len(os.Args) != 3 || os.Args[1] != "-flows" {
		fmt.Fprintln(os.Stderr, "usage: bench [-flows v1,v2,...]")
		os.Exit(2)
	}
	var vals []int
	for _, s := range strings.Split(os.Args[2], ",") {
		v, err := strconv.Atoi(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		vals = append(vals, v)
	}
	passes := []pass{}
	for _, l := range lanes {
		for k := 0; k < l.sources; k++ {
			for _, v := range vals {
				bench.Sinks = map[int]any{}
				bench.SelLane, bench.SelSrc, bench.SelVal = l.name, k, v
				l.run()
				passes = append(passes, pass{l.name, k, v, bench.Sinks})
			}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(passes); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
