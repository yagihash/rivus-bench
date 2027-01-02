package main

import (
	"fmt"
	"io"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// callback--fmt-write: for each type a flow function and two controls, each of which differs from it in one line.

type WInt struct{}

func (WInt) Write(b []byte) (int, error) {rt.P("fixture.go:14:13 WInt.Write")
	var v int
	_, _ = fmt.Sscan(string(b), &v)
	sink(v)
	return len(b), nil
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	s, k := source(), 20
	_, _ = s, k
	w, d := io.Writer(WInt{}), io.Discard
	_, _ = fmt.Fprint(w, s)
	_, _ = fmt.Fprint(d, k)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	s, k := source(), 20
	_, _ = s, k
	d, w := io.Writer(WInt{}), io.Discard
	_, _ = fmt.Fprint(w, s)
	_, _ = fmt.Fprint(d, k)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	s, k := source(), 20
	_, _ = s, k
	w, d := io.Writer(WInt{}), io.Discard
	_, _ = fmt.Fprint(w, k)
	_, _ = fmt.Fprint(d, k)
}

type WString struct{}

func (WString) Write(b []byte) (int, error) {rt.P("fixture.go:47:16 WString.Write")
	var v string
	_, _ = fmt.Sscan(string(b), &v)
	sinkString(v)
	return len(b), nil
}

func flow_string() {rt.P("fixture.go:54:6 flow_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	w, d := io.Writer(WString{}), io.Discard
	_, _ = fmt.Fprint(w, s)
	_, _ = fmt.Fprint(d, k)
}

func ctrl_string() {rt.P("fixture.go:62:6 ctrl_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	d, w := io.Writer(WString{}), io.Discard
	_, _ = fmt.Fprint(w, s)
	_, _ = fmt.Fprint(d, k)
}

func ctrl2_string() {rt.P("fixture.go:70:6 ctrl2_string")
	s, k := sourceString(), "c20"
	_, _ = s, k
	w, d := io.Writer(WString{}), io.Discard
	_, _ = fmt.Fprint(w, k)
	_, _ = fmt.Fprint(d, k)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
