package main

import (
	"bytes"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--arg-other: for each type a flow function and its control, which differs from it in one line.

func emit(w io.Writer, s string) {rt.P("fixture.go:12:6 emit")
	io.WriteString(w, s)
}

func flow_string() {rt.P("fixture.go:16:6 flow_string")
	var b, other bytes.Buffer
	_ = &other
	s := sourceString()
	emit(&b, s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:24:6 ctrl_string")
	var b, other bytes.Buffer
	_ = &other
	s := sourceString()
	emit(&b, s)
	sinkString(other.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
