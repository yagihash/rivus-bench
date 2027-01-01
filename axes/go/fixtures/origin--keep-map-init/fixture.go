package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--keep-map-init: for each type a flow function and two controls, each of which differs from it in one line.

type objInt struct{ a int }

type QInt struct{ m map[string]*objInt }

func (q *QInt) mk(key string, v int) *objInt {rt.P("fixture.go:11:16 QInt.mk")
	x := &objInt{a: v}
	q.m[key] = x
	return x
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	q := &QInt{m: map[string]*objInt{}}
	s, k := source(), 20
	_ = s
	q.mk("b", k)
	q.mk("a", s)
	sink(q.m["a"].a)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	q := &QInt{m: map[string]*objInt{}}
	s, k := source(), 20
	_ = s
	q.mk("b", k)
	q.mk("a", s)
	sink(q.m["b"].a)
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	q := &QInt{m: map[string]*objInt{}}
	s, k := source(), 20
	_ = s
	q.mk("b", k)
	q.mk("a", k)
	sink(q.m["a"].a)
}

type objString struct{ a string }

type QString struct{ m map[string]*objString }

func (q *QString) mk(key string, v string) *objString {rt.P("fixture.go:48:19 QString.mk")
	x := &objString{a: v}
	q.m[key] = x
	return x
}

func flow_string() {rt.P("fixture.go:54:6 flow_string")
	q := &QString{m: map[string]*objString{}}
	s, k := sourceString(), "c20"
	_ = s
	q.mk("b", k)
	q.mk("a", s)
	sinkString(q.m["a"].a)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	q := &QString{m: map[string]*objString{}}
	s, k := sourceString(), "c20"
	_ = s
	q.mk("b", k)
	q.mk("a", s)
	sinkString(q.m["b"].a)
}

func ctrl2_string() {rt.P("fixture.go:72:6 ctrl2_string")
	q := &QString{m: map[string]*objString{}}
	s, k := sourceString(), "c20"
	_ = s
	q.mk("b", k)
	q.mk("a", k)
	sinkString(q.m["a"].a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
