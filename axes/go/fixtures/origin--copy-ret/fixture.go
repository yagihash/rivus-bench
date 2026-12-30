package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--copy-ret: for each type a flow function and two controls, each of which differs from it in one line.

type UInt struct{ a int }

type QInt struct {
	u *UInt
	n int
}

func newQInt() *QInt {rt.P("fixture.go:14:6 newQInt")
	return &QInt{u: &UInt{a: 30}, n: 30}
}

func shallowInt(q *QInt) *QInt {rt.P("fixture.go:18:6 shallowInt")
	a := new(QInt)
	*a = *q
	return a
}

func flow_int() {rt.P("fixture.go:24:6 flow_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := shallowInt(q)
	a.u.a = s
	sink(q.u.a)
}

func ctrl_int() {rt.P("fixture.go:34:6 ctrl_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := shallowInt(q)
	a.u.a = s
	sink(q2.u.a)
}

func ctrl2_int() {rt.P("fixture.go:44:6 ctrl2_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := shallowInt(q)
	a.u.a = k
	sink(q.u.a)
}

type UString struct{ a string }

type QString struct {
	u *UString
	n string
}

func newQString() *QString {rt.P("fixture.go:61:6 newQString")
	return &QString{u: &UString{a: "c30"}, n: "c30"}
}

func shallowString(q *QString) *QString {rt.P("fixture.go:65:6 shallowString")
	a := new(QString)
	*a = *q
	return a
}

func flow_string() {rt.P("fixture.go:71:6 flow_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := shallowString(q)
	a.u.a = s
	sinkString(q.u.a)
}

func ctrl_string() {rt.P("fixture.go:81:6 ctrl_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := shallowString(q)
	a.u.a = s
	sinkString(q2.u.a)
}

func ctrl2_string() {rt.P("fixture.go:91:6 ctrl2_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := shallowString(q)
	a.u.a = k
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
