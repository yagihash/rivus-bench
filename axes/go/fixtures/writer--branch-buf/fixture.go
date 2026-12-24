package main

import (
	"bytes"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--branch-buf: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:12:6 flow_string")
	var b, other, third bytes.Buffer
	_ = &third
	var w io.Writer = &other
	if rt.D() {
		w = &b
	}
	s := sourceString()
	io.WriteString(w, s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:24:6 ctrl_string")
	var b, other, third bytes.Buffer
	_ = &third
	var w io.Writer = &other
	if rt.D() {
		w = &third
	}
	s := sourceString()
	io.WriteString(w, s)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
