package main

import (
	"bytes"
	"io"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--arg-2: for each type a flow function and its control, which differs from it in one line.

func emit(w io.Writer, s string) {rt.P("fixture.go:13:6 emit")
	io.WriteString(w, s)
}

func mid(w io.Writer, s string) {rt.P("fixture.go:17:6 mid")
	emit(w, s)
}

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	var b bytes.Buffer
	s := sourceString()
	mid(&b, s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:28:6 ctrl_string")
	var b bytes.Buffer
	s := sourceString()
	mid(os.Stderr, s)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
