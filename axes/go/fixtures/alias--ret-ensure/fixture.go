package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-ensure: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

type tableInt struct{ m map[string]*objInt }

func (t *tableInt) ensure(k string) *objInt {rt.P("fixture.go:11:20 tableInt.ensure")
	e, ok := t.m[k]
	if !ok {
		e = &objInt{a: 20}
		t.m[k] = e
	}
	return e
}

func flow_int() {rt.P("fixture.go:20:6 flow_int")
	t := &tableInt{m: map[string]*objInt{"b": {a: 30}}}
	t.ensure("a").a = source()
	t.ensure("a")
	sink(t.m["a"].a)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	t := &tableInt{m: map[string]*objInt{"b": {a: 30}}}
	t.ensure("b").a = source()
	t.ensure("a")
	sink(t.m["a"].a)
}

type objString struct{ a string }

type tableString struct{ m map[string]*objString }

func (t *tableString) ensure(k string) *objString {rt.P("fixture.go:38:23 tableString.ensure")
	e, ok := t.m[k]
	if !ok {
		e = &objString{a: "c20"}
		t.m[k] = e
	}
	return e
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	t := &tableString{m: map[string]*objString{"b": {a: "c30"}}}
	t.ensure("a").a = sourceString()
	t.ensure("a")
	sinkString(t.m["a"].a)
}

func ctrl_string() {rt.P("fixture.go:54:6 ctrl_string")
	t := &tableString{m: map[string]*objString{"b": {a: "c30"}}}
	t.ensure("b").a = sourceString()
	t.ensure("a")
	sinkString(t.m["a"].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
