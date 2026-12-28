package main

import (
	"bufio"
	"bytes"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--bufio: for each type a flow function and its control, which differs from it in one line.

func flow_string() {rt.P("fixture.go:13:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	w := bufio.NewWriter(&b)
	s := sourceString()
	io.WriteString(w, s)
	w.Flush()
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:23:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	w := bufio.NewWriter(&c)
	s := sourceString()
	io.WriteString(w, s)
	w.Flush()
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
