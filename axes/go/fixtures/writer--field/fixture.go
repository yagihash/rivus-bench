package main

import (
	"bytes"
	"io"
	"os"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--field: for each type a flow function and its control, which differs from it in one line.

type holder struct {
	out io.Writer
}

func (h *holder) write(s string) {rt.P("fixture.go:17:18 holder.write")
	io.WriteString(h.out, s)
}

func flow_string() {rt.P("fixture.go:21:6 flow_string")
	var b bytes.Buffer
	h := &holder{out: &b}
	s := sourceString()
	h.write(s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:29:6 ctrl_string")
	var b bytes.Buffer
	h := &holder{out: os.Stderr}
	s := sourceString()
	h.write(s)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
