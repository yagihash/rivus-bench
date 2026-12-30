package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--hold-method: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type CInt struct{ o *objInt }

func mkInt(o *objInt) *CInt {rt.P("fixture.go:11:6 mkInt")
	return &CInt{o}
}

func (c *CInt) set(v int) {rt.P("fixture.go:15:16 CInt.set")
	c.o.a = v
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := mkInt(o)
	c.set(s)
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := mkInt(o)
	c.set(s)
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:39:6 ctrl2_int")
	o := &objInt{a: 30}
	o2 := &objInt{a: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	c := mkInt(o)
	c.set(k)
	sink(o.a)
}

type objString struct{ a string }

type CString struct{ o *objString }

func mkString(o *objString) *CString {rt.P("fixture.go:53:6 mkString")
	return &CString{o}
}

func (c *CString) set(v string) {rt.P("fixture.go:57:19 CString.set")
	c.o.a = v
}

func flow_string() {rt.P("fixture.go:61:6 flow_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := mkString(o)
	c.set(s)
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:71:6 ctrl_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := mkString(o)
	c.set(s)
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:81:6 ctrl2_string")
	o := &objString{a: "c30"}
	o2 := &objString{a: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	c := mkString(o)
	c.set(k)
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
