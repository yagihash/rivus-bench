package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--put-addr: for each type a flow function and two controls, each of which differs from it in one line.

type QInt struct{ arr [2]int }

type AInt struct{ p *int }

func setpInt(a *AInt, q *QInt) {rt.P("fixture.go:11:6 setpInt")
	a.p = &q.arr[1]
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	q := &QInt{arr: [2]int{30, 30}}
	q2 := &QInt{arr: [2]int{30, 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setpInt(a, q)
	*a.p = s
	sink(q.arr[1])
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	q := &QInt{arr: [2]int{30, 30}}
	q2 := &QInt{arr: [2]int{30, 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setpInt(a, q)
	*a.p = s
	sink(q2.arr[1])
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	q := &QInt{arr: [2]int{30, 30}}
	q2 := &QInt{arr: [2]int{30, 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setpInt(a, q)
	*a.p = k
	sink(q.arr[1])
}

type QString struct{ arr [2]string }

type AString struct{ p *string }

func setpString(a *AString, q *QString) {rt.P("fixture.go:52:6 setpString")
	a.p = &q.arr[1]
}

func flow_string() {rt.P("fixture.go:56:6 flow_string")
	q := &QString{arr: [2]string{"c30", "c30"}}
	q2 := &QString{arr: [2]string{"c30", "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setpString(a, q)
	*a.p = s
	sinkString(q.arr[1])
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	q := &QString{arr: [2]string{"c30", "c30"}}
	q2 := &QString{arr: [2]string{"c30", "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setpString(a, q)
	*a.p = s
	sinkString(q2.arr[1])
}

func ctrl2_string() {rt.P("fixture.go:78:6 ctrl2_string")
	q := &QString{arr: [2]string{"c30", "c30"}}
	q2 := &QString{arr: [2]string{"c30", "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setpString(a, q)
	*a.p = k
	sinkString(q.arr[1])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
