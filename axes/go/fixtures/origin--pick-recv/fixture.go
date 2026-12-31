package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--pick-recv: for each type a flow function and two controls, each of which differs from it in one line.

type CellInt struct{ a int }

type AInt struct{ x *CellInt }

type GetterInt interface{ get() *CellInt }

func (v AInt) get() *CellInt {rt.P("fixture.go:13:15 AInt.get")
	return v.x
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	v := AInt{&CellInt{a: 30}}
	other := AInt{&CellInt{a: 30}}
	third := AInt{&CellInt{a: 30}}
	s, k := source(), 20
	_, _, _ = third, s, k
	var n GetterInt = v
	if rt.D() {
		n = other
	}
	n.get().a = s
	sink(v.x.a)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	v := AInt{&CellInt{a: 30}}
	other := AInt{&CellInt{a: 30}}
	third := AInt{&CellInt{a: 30}}
	s, k := source(), 20
	_, _, _ = third, s, k
	var n GetterInt = v
	if rt.D() {
		n = other
	}
	n.get().a = s
	sink(third.x.a)
}

func ctrl2_int() {rt.P("fixture.go:45:6 ctrl2_int")
	v := AInt{&CellInt{a: 30}}
	other := AInt{&CellInt{a: 30}}
	third := AInt{&CellInt{a: 30}}
	s, k := source(), 20
	_, _, _ = third, s, k
	var n GetterInt = v
	if rt.D() {
		n = other
	}
	n.get().a = k
	sink(v.x.a)
}

type CellString struct{ a string }

type AString struct{ x *CellString }

type GetterString interface{ get() *CellString }

func (v AString) get() *CellString {rt.P("fixture.go:65:18 AString.get")
	return v.x
}

func flow_string() {rt.P("fixture.go:69:6 flow_string")
	v := AString{&CellString{a: "c30"}}
	other := AString{&CellString{a: "c30"}}
	third := AString{&CellString{a: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = third, s, k
	var n GetterString = v
	if rt.D() {
		n = other
	}
	n.get().a = s
	sinkString(v.x.a)
}

func ctrl_string() {rt.P("fixture.go:83:6 ctrl_string")
	v := AString{&CellString{a: "c30"}}
	other := AString{&CellString{a: "c30"}}
	third := AString{&CellString{a: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = third, s, k
	var n GetterString = v
	if rt.D() {
		n = other
	}
	n.get().a = s
	sinkString(third.x.a)
}

func ctrl2_string() {rt.P("fixture.go:97:6 ctrl2_string")
	v := AString{&CellString{a: "c30"}}
	other := AString{&CellString{a: "c30"}}
	third := AString{&CellString{a: "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = third, s, k
	var n GetterString = v
	if rt.D() {
		n = other
	}
	n.get().a = k
	sinkString(v.x.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
