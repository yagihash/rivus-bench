package main

import (
	"bytes"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--write-to: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:11:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	s := sourceString()
	src := bytes.NewBufferString(s)
	src.WriteTo(&b)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:20:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	s := sourceString()
	src := bytes.NewBufferString(s)
	src.WriteTo(&c)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
