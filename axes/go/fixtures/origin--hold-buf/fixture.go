package main

import (
	"bytes"
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--hold-buf: for each type a flow function and two controls, each of which differs from it in one line.

type CInt struct{ b *bytes.Buffer }

func mkInt(b *bytes.Buffer) *CInt {rt.P("fixture.go:14:6 mkInt")
	return &CInt{b}
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	b := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	s, k := source(), 20
	_, _, _ = b2, s, k
	c := mkInt(b)
	c.b.WriteString(fmt.Sprint(s))
	var v int
	_, _ = fmt.Sscan(b.String(), &v)
	sink(v)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	b := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	s, k := source(), 20
	_, _, _ = b2, s, k
	c := mkInt(b)
	c.b.WriteString(fmt.Sprint(s))
	var v int
	_, _ = fmt.Sscan(b2.String(), &v)
	sink(v)
}

func ctrl2_int() {rt.P("fixture.go:42:6 ctrl2_int")
	b := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	s, k := source(), 20
	_, _, _ = b2, s, k
	c := mkInt(b)
	c.b.WriteString(fmt.Sprint(k))
	var v int
	_, _ = fmt.Sscan(b.String(), &v)
	sink(v)
}

type CString struct{ b *bytes.Buffer }

func mkString(b *bytes.Buffer) *CString {rt.P("fixture.go:56:6 mkString")
	return &CString{b}
}

func flow_string() {rt.P("fixture.go:60:6 flow_string")
	b := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	s, k := sourceString(), "c20"
	_, _, _ = b2, s, k
	c := mkString(b)
	c.b.WriteString(fmt.Sprint(s))
	var v string
	_, _ = fmt.Sscan(b.String(), &v)
	sinkString(v)
}

func ctrl_string() {rt.P("fixture.go:72:6 ctrl_string")
	b := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	s, k := sourceString(), "c20"
	_, _, _ = b2, s, k
	c := mkString(b)
	c.b.WriteString(fmt.Sprint(s))
	var v string
	_, _ = fmt.Sscan(b2.String(), &v)
	sinkString(v)
}

func ctrl2_string() {rt.P("fixture.go:84:6 ctrl2_string")
	b := new(bytes.Buffer)
	b2 := new(bytes.Buffer)
	s, k := sourceString(), "c20"
	_, _, _ = b2, s, k
	c := mkString(b)
	c.b.WriteString(fmt.Sprint(k))
	var v string
	_, _ = fmt.Sscan(b.String(), &v)
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
