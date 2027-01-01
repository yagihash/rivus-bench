package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--copy-back: for each type a flow function and two controls, each of which differs from it in one line.

type PInt struct{ a int }

type QInt struct {
	p *PInt
	n int
}

func fInt(q *QInt) {rt.P("fixture.go:14:6 fInt")
	b := *q
	b.n = 30
	*q = b
}

func gInt(q *QInt) {rt.P("fixture.go:20:6 gInt")
	b := *q
	b.p = &PInt{a: 30}
	*q = b
}

func flow_int() {rt.P("fixture.go:26:6 flow_int")
	q := &QInt{p: &PInt{a: 30}, n: 30}
	s, k := source(), 20
	_, _ = s, k
	q.p.a = s
	fInt(q)
	sink(q.p.a)
}

func ctrl_int() {rt.P("fixture.go:35:6 ctrl_int")
	q := &QInt{p: &PInt{a: 30}, n: 30}
	s, k := source(), 20
	_, _ = s, k
	q.p.a = s
	gInt(q)
	sink(q.p.a)
}

func ctrl2_int() {rt.P("fixture.go:44:6 ctrl2_int")
	q := &QInt{p: &PInt{a: 30}, n: 30}
	s, k := source(), 20
	_, _ = s, k
	q.p.a = k
	fInt(q)
	sink(q.p.a)
}

type PString struct{ a string }

type QString struct {
	p *PString
	n string
}

func fString(q *QString) {rt.P("fixture.go:60:6 fString")
	b := *q
	b.n = "c30"
	*q = b
}

func gString(q *QString) {rt.P("fixture.go:66:6 gString")
	b := *q
	b.p = &PString{a: "c30"}
	*q = b
}

func flow_string() {rt.P("fixture.go:72:6 flow_string")
	q := &QString{p: &PString{a: "c30"}, n: "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	q.p.a = s
	fString(q)
	sinkString(q.p.a)
}

func ctrl_string() {rt.P("fixture.go:81:6 ctrl_string")
	q := &QString{p: &PString{a: "c30"}, n: "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	q.p.a = s
	gString(q)
	sinkString(q.p.a)
}

func ctrl2_string() {rt.P("fixture.go:90:6 ctrl2_string")
	q := &QString{p: &PString{a: "c30"}, n: "c30"}
	s, k := sourceString(), "c20"
	_, _ = s, k
	q.p.a = k
	fString(q)
	sinkString(q.p.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
