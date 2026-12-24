package main

import (
	"bytes"
	"io"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--shared: for each type a flow function and its control, which differs from it in one line.

func emit(w io.Writer, s string) {rt.P("fixture.go:13:6 emit")
	io.WriteString(w, s)
}

func flow_string() {rt.P("fixture.go:17:6 flow_string")
	var b bytes.Buffer
	x, y := sourceString(), "c20"
	emit(&b, x)
	emit(os.Stderr, y)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:25:6 ctrl_string")
	var b bytes.Buffer
	x, y := "c20", sourceString()
	emit(&b, x)
	emit(os.Stderr, y)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
