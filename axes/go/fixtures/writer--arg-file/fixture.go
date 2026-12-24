package main

import (
	"bytes"
	"io"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--arg-file: for each type a flow function and its control, which differs from it in one line.

func emit(w io.Writer, s string) {rt.P("fixture.go:13:6 emit")
	io.WriteString(w, s)
}

func flow_string() {rt.P("fixture.go:17:6 flow_string")
	var b bytes.Buffer
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return
	}
	s := sourceString()
	emit(&b, s)
	sinkString(b.String())
	f.Close()
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	var b bytes.Buffer
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		return
	}
	s := sourceString()
	emit(f, s)
	sinkString(b.String())
	f.Close()
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
