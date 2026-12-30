package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--hold-both: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type CInt struct{ o *objInt }

func mkInt() (*CInt, *objInt) {rt.P("fixture.go:11:6 mkInt")
	o := &objInt{a: 30}
	return &CInt{o}, o
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.o.a = s
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.o.a = s
	sink(o2.a)
}

func ctrl2_int() {rt.P("fixture.go:34:6 ctrl2_int")
	c, o := mkInt()
	c2, o2 := mkInt()
	s, k := source(), 20
	_, _, _, _, _ = o, c2, o2, s, k
	c.o.a = k
	sink(o.a)
}

type objString struct{ a string }

type CString struct{ o *objString }

func mkString() (*CString, *objString) {rt.P("fixture.go:47:6 mkString")
	o := &objString{a: "c30"}
	return &CString{o}, o
}

func flow_string() {rt.P("fixture.go:52:6 flow_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.o.a = s
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:61:6 ctrl_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.o.a = s
	sinkString(o2.a)
}

func ctrl2_string() {rt.P("fixture.go:70:6 ctrl2_string")
	c, o := mkString()
	c2, o2 := mkString()
	s, k := sourceString(), "c20"
	_, _, _, _, _ = o, c2, o2, s, k
	c.o.a = k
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
