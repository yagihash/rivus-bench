package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--copy-direct: for each type a flow function and two controls, each of which differs from it in one line.

type UInt struct{ a int }

type QInt struct {
	u *UInt
	n int
}

func newQInt() *QInt {rt.P("fixture.go:14:6 newQInt")
	return &QInt{u: &UInt{a: 30}, n: 30}
}

func flow_int() {rt.P("fixture.go:18:6 flow_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := new(QInt)
	*a = *q
	a.n = s
	sink(a.n)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := new(QInt)
	*a = *q
	a.n = s
	sink(q.n)
}

func ctrl2_int() {rt.P("fixture.go:40:6 ctrl2_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := new(QInt)
	*a = *q
	a.n = k
	sink(a.n)
}

type UString struct{ a string }

type QString struct {
	u *UString
	n string
}

func newQString() *QString {rt.P("fixture.go:58:6 newQString")
	return &QString{u: &UString{a: "c30"}, n: "c30"}
}

func flow_string() {rt.P("fixture.go:62:6 flow_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := new(QString)
	*a = *q
	a.n = s
	sinkString(a.n)
}

func ctrl_string() {rt.P("fixture.go:73:6 ctrl_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := new(QString)
	*a = *q
	a.n = s
	sinkString(q.n)
}

func ctrl2_string() {rt.P("fixture.go:84:6 ctrl2_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := new(QString)
	*a = *q
	a.n = k
	sinkString(a.n)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
