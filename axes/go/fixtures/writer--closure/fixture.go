package main

import (
	"bytes"
	"io"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--closure: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:13:6 flow_string")
	var b bytes.Buffer
	var w io.Writer = &b
	s := sourceString()
	write := func() {rt.P("fixture.go:17:11 func-lit")
		io.WriteString(w, s)
	}
	write()
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:24:6 ctrl_string")
	var b bytes.Buffer
	var w io.Writer = os.Stderr
	s := sourceString()
	write := func() {rt.P("fixture.go:28:11 func-lit")
		io.WriteString(w, s)
	}
	write()
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
