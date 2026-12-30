package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--copy-wrap-ptrs: for each type a flow function and two controls, each of which differs from it in one line.

type UInt struct{ a int }

type QInt struct {
	u *UInt
	n int
}

func newQInt() *QInt {rt.P("fixture.go:14:6 newQInt")
	return &QInt{u: &UInt{a: 30}, n: 30}
}

func wrapInt(q *QInt) []*QInt {rt.P("fixture.go:18:6 wrapInt")
	a := *q
	return []*QInt{&a}
}

func flow_int() {rt.P("fixture.go:23:6 flow_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	wrapInt(q)[0].u.a = s
	sink(q.u.a)
}

func ctrl_int() {rt.P("fixture.go:32:6 ctrl_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	wrapInt(q)[0].u.a = s
	sink(q2.u.a)
}

func ctrl2_int() {rt.P("fixture.go:41:6 ctrl2_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	wrapInt(q)[0].u.a = k
	sink(q.u.a)
}

type UString struct{ a string }

type QString struct {
	u *UString
	n string
}

func newQString() *QString {rt.P("fixture.go:57:6 newQString")
	return &QString{u: &UString{a: "c30"}, n: "c30"}
}

func wrapString(q *QString) []*QString {rt.P("fixture.go:61:6 wrapString")
	a := *q
	return []*QString{&a}
}

func flow_string() {rt.P("fixture.go:66:6 flow_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	wrapString(q)[0].u.a = s
	sinkString(q.u.a)
}

func ctrl_string() {rt.P("fixture.go:75:6 ctrl_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	wrapString(q)[0].u.a = s
	sinkString(q2.u.a)
}

func ctrl2_string() {rt.P("fixture.go:84:6 ctrl2_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	wrapString(q)[0].u.a = k
	sinkString(q.u.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
