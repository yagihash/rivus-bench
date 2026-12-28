package main

import (
	"bytes"
	"encoding/json"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--json-enc: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:12:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	w := json.NewEncoder(&b)
	s := sourceString()
	w.Encode(s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:21:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	w := json.NewEncoder(&c)
	s := sourceString()
	w.Encode(s)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
