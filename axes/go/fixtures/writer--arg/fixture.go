package main

import (
	"bytes"
	"io"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--arg: for each type a flow function and its control, which differs from it in one line.

func emit(w io.Writer, s string) {rt.P("fixture.go:13:6 emit")
	io.WriteString(w, s)
}

func flow_string() {rt.P("fixture.go:17:6 flow_string")
	var b bytes.Buffer
	s := sourceString()
	emit(&b, s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:24:6 ctrl_string")
	var b bytes.Buffer
	s := sourceString()
	emit(os.Stderr, s)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
