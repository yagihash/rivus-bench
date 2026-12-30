package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--copy-addr: for each type a flow function and two controls, each of which differs from it in one line.

type UInt struct{ a int }

type QInt struct {
	u *UInt
	n int
}

func newQInt() *QInt {rt.P("fixture.go:14:6 newQInt")
	return &QInt{u: &UInt{a: 30}, n: 30}
}

type AInt struct{ p *int }

func setInt(a *AInt, q *QInt) {rt.P("fixture.go:20:6 setInt")
	a.p = &q.n
}

func flow_int() {rt.P("fixture.go:24:6 flow_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setInt(a, q)
	*a.p = s
	sink(q.n)
}

func ctrl_int() {rt.P("fixture.go:35:6 ctrl_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setInt(a, q)
	*a.p = s
	sink(q2.n)
}

func ctrl2_int() {rt.P("fixture.go:46:6 ctrl2_int")
	q := newQInt()
	q2 := newQInt()
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setInt(a, q)
	*a.p = k
	sink(q.n)
}

type UString struct{ a string }

type QString struct {
	u *UString
	n string
}

func newQString() *QString {rt.P("fixture.go:64:6 newQString")
	return &QString{u: &UString{a: "c30"}, n: "c30"}
}

type AString struct{ p *string }

func setString(a *AString, q *QString) {rt.P("fixture.go:70:6 setString")
	a.p = &q.n
}

func flow_string() {rt.P("fixture.go:74:6 flow_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setString(a, q)
	*a.p = s
	sinkString(q.n)
}

func ctrl_string() {rt.P("fixture.go:85:6 ctrl_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setString(a, q)
	*a.p = s
	sinkString(q2.n)
}

func ctrl2_string() {rt.P("fixture.go:96:6 ctrl2_string")
	q := newQString()
	q2 := newQString()
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setString(a, q)
	*a.p = k
	sinkString(q.n)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
