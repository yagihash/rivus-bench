package main

import (
	"bytes"
	"fmt"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--box-field: for each type a flow function and two controls, each of which differs from it in one line.

type in struct {
	out io.Writer
}

type box struct {
	w io.Writer
}

func emit(p in, v string) {rt.P("fixture.go:21:6 emit")
	x := &box{p.out}
	fmt.Fprint(x.w, v)
}

func flow_string() {rt.P("fixture.go:26:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	emit(in{&b}, s)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:35:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	emit(in{&b}, s)
	sinkString(c.String())
}

func ctrl2_string() {rt.P("fixture.go:44:6 ctrl2_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	emit(in{&b}, k)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
