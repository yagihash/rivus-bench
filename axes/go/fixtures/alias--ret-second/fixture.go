package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-second: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

type twoInt struct{ first, second *objInt }

func (t *twoInt) pair() (*objInt, *objInt) {rt.P("fixture.go:11:18 twoInt.pair")
	return t.first, t.second
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	t := &twoInt{first: &objInt{a: 20}, second: &objInt{a: 30}}
	_, p := t.pair()
	p.a = source()
	sink(t.second.a)
}

func ctrl_int() {rt.P("fixture.go:22:6 ctrl_int")
	t := &twoInt{first: &objInt{a: 20}, second: &objInt{a: 30}}
	p, _ := t.pair()
	p.a = source()
	sink(t.second.a)
}

type objString struct{ a string }

type twoString struct{ first, second *objString }

func (t *twoString) pair() (*objString, *objString) {rt.P("fixture.go:33:21 twoString.pair")
	return t.first, t.second
}

func flow_string() {rt.P("fixture.go:37:6 flow_string")
	t := &twoString{first: &objString{a: "c20"}, second: &objString{a: "c30"}}
	_, p := t.pair()
	p.a = sourceString()
	sinkString(t.second.a)
}

func ctrl_string() {rt.P("fixture.go:44:6 ctrl_string")
	t := &twoString{first: &objString{a: "c20"}, second: &objString{a: "c30"}}
	p, _ := t.pair()
	p.a = sourceString()
	sinkString(t.second.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
