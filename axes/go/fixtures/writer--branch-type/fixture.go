package main

import (
	"bytes"
	"io"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--branch-type: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:13:6 flow_string")
	var b bytes.Buffer
	w := io.Discard
	if rt.D() {
		w = &b
	}
	s := sourceString()
	io.WriteString(w, s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:24:6 ctrl_string")
	var b bytes.Buffer
	w := io.Discard
	if rt.D() {
		w = os.Stderr
	}
	s := sourceString()
	io.WriteString(w, s)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
