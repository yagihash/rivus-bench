package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// shared--child: for each type a flow function and its control, which differs from it in one line.

type leafInt struct{ v int }

type regInt struct{ l, r *leafInt }

func (g *regInt) left() *leafInt {rt.P("fixture.go:11:18 regInt.left")
	return g.l
}

func (g *regInt) right() *leafInt {rt.P("fixture.go:15:18 regInt.right")
	return g.r
}

var oneIntReg = &regInt{l: &leafInt{v: 20}, r: &leafInt{v: 30}}

func oneInt() *regInt {rt.P("fixture.go:21:6 oneInt")
	return oneIntReg
}

func flow_int() {rt.P("fixture.go:25:6 flow_int")
	oneInt().left().v = source()
	sink(oneInt().left().v)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	oneInt().left().v = source()
	sink(oneInt().right().v)
}

type leafString struct{ v string }

type regString struct{ l, r *leafString }

func (g *regString) left() *leafString {rt.P("fixture.go:39:21 regString.left")
	return g.l
}

func (g *regString) right() *leafString {rt.P("fixture.go:43:21 regString.right")
	return g.r
}

var oneStringReg = &regString{l: &leafString{v: "c20"}, r: &leafString{v: "c30"}}

func oneString() *regString {rt.P("fixture.go:49:6 oneString")
	return oneStringReg
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	oneString().left().v = sourceString()
	sinkString(oneString().left().v)
}

func ctrl_string() {rt.P("fixture.go:58:6 ctrl_string")
	oneString().left().v = sourceString()
	sinkString(oneString().right().v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
