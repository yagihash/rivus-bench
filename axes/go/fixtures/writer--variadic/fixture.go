package main

import (
	"bytes"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// writer--variadic: for each type a flow function and two controls, each of which differs from it in one line.

func emit(v string, ws ...io.Writer) {rt.P("fixture.go:12:6 emit")
	for _, w := range ws {
		io.WriteString(w, v)
	}
}

func flow_string() {rt.P("fixture.go:18:6 flow_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	emit(s, &b)
	sinkString(b.String())
}

func ctrl_string() {rt.P("fixture.go:27:6 ctrl_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	emit(s, &b)
	sinkString(c.String())
}

func ctrl2_string() {rt.P("fixture.go:36:6 ctrl2_string")
	var b, c bytes.Buffer
	_ = &c
	s, k := sourceString(), "c20"
	_, _ = s, k
	emit(k, &b)
	sinkString(b.String())
}

var flowVariants = map[string]func(){
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
