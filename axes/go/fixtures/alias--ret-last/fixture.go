package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// alias--ret-last: for each type a flow function and its control, which differs from it in one line.

type objInt struct{ a int }

type listInt struct{ xs []*objInt }

func (t *listInt) first() *objInt {rt.P("fixture.go:11:19 listInt.first")
	return t.xs[0]
}

func (t *listInt) last() *objInt {rt.P("fixture.go:15:19 listInt.last")
	return t.xs[len(t.xs)-1]
}

func flow_int() {rt.P("fixture.go:19:6 flow_int")
	t := &listInt{xs: []*objInt{{a: 20}, {a: 30}}}
	t.last().a = source()
	sink(t.xs[1].a)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	t := &listInt{xs: []*objInt{{a: 20}, {a: 30}}}
	t.first().a = source()
	sink(t.xs[1].a)
}

type objString struct{ a string }

type listString struct{ xs []*objString }

func (t *listString) first() *objString {rt.P("fixture.go:35:22 listString.first")
	return t.xs[0]
}

func (t *listString) last() *objString {rt.P("fixture.go:39:22 listString.last")
	return t.xs[len(t.xs)-1]
}

func flow_string() {rt.P("fixture.go:43:6 flow_string")
	t := &listString{xs: []*objString{{a: "c20"}, {a: "c30"}}}
	t.last().a = sourceString()
	sinkString(t.xs[1].a)
}

func ctrl_string() {rt.P("fixture.go:49:6 ctrl_string")
	t := &listString{xs: []*objString{{a: "c20"}, {a: "c30"}}}
	t.first().a = sourceString()
	sinkString(t.xs[1].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
