package main

import (
	"bytes"
	"encoding/csv"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--csv: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:12:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	w := csv.NewWriter(&b)
	s := sourceString()
	w.Write([]string{s})
	w.Flush()
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:22:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	w := csv.NewWriter(&c)
	s := sourceString()
	w.Write([]string{s})
	w.Flush()
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
