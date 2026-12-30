package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--hold-nested: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type CInt struct{ o *objInt }

func mkInt(o *objInt) *CInt {rt.P("fixture.go:11:6 mkInt")
	return &CInt{o}
}

type DInt struct{ c *CInt }

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	d := &DInt{mkInt(o)}
	d.c.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	d := &DInt{mkInt(o)}
	d.c.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	d := &DInt{mkInt(o)}
	d.c.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type CString struct{ o *objString }

func mkString(o *objString) *CString {rt.P("fixture.go:51:6 mkString")
	return &CString{o}
}

type DString struct{ c *CString }

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	d := &DString{mkString(o)}
	d.c.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	d := &DString{mkString(o)}
	d.c.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:77:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	d := &DString{mkString(o)}
	d.c.o.a = k
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
