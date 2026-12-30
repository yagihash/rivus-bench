package main

import (
	"bufio"
	"bytes"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--bufio-copy: for each type a flow function and two controls, each of which differs from it in one line.

func flow_string() {rt.P("fixture.go:12:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	var x bufio.Writer = *bufio.NewWriter(&b)
	x.WriteString(s)
	x.Flush()
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:23:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	var x bufio.Writer = *bufio.NewWriter(&b)
	x.WriteString(s)
	x.Flush()
	sinkString(c.String())
}

func ctrl2_string() {rt.P("fixture.go:34:6 ctrl2_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	var x bufio.Writer = *bufio.NewWriter(&b)
	x.WriteString(k)
	x.Flush()
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
