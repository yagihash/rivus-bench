package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--keep-list: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

var lInt []*objInt

func mkInt() *objInt {rt.P("fixture.go:11:6 mkInt")
	x := &objInt{a: 30}
	lInt = append(lInt, x)
	return x
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	lInt = nil
	x := mkInt()
	mkInt()
	s, k := source(), 20
	_, _ = s, k
	x.a = s
	sink(lInt[0].a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	lInt = nil
	x := mkInt()
	mkInt()
	s, k := source(), 20
	_, _ = s, k
	x.a = s
	sink(lInt[1].a)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	lInt = nil
	x := mkInt()
	mkInt()
	s, k := source(), 20
	_, _ = s, k
	x.a = k
	sink(lInt[0].a)
}

type objString struct{ a string }

var lString []*objString

func mkString() *objString {rt.P("fixture.go:51:6 mkString")
	x := &objString{a: "c30"}
	lString = append(lString, x)
	return x
}

func flow_string() {rt.P("fixture.go:57:6 flow_string")
	lString = nil
	x := mkString()
	mkString()
	s, k := sourceString(), "c20"
	_, _ = s, k
	x.a = s
	sinkString(lString[0].a)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	lString = nil
	x := mkString()
	mkString()
	s, k := sourceString(), "c20"
	_, _ = s, k
	x.a = s
	sinkString(lString[1].a)
}

func ctrl2_string() {rt.P("fixture.go:77:6 ctrl2_string")
	lString = nil
	x := mkString()
	mkString()
	s, k := sourceString(), "c20"
	_, _ = s, k
	x.a = k
	sinkString(lString[0].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
