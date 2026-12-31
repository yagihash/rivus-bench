package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--put-sub: for each type a flow function and two controls, each of which differs from it in one line.

type QInt struct{ arr [2]int }

type AInt struct{ s []int }

func setsInt(a *AInt, q *QInt) {rt.P("fixture.go:11:6 setsInt")
	a.s = q.arr[:]
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	q := &QInt{arr: [2]int{30, 30}}
	q2 := &QInt{arr: [2]int{30, 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setsInt(a, q)
	a.s[0] = s
	sink(q.arr[0])
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	q := &QInt{arr: [2]int{30, 30}}
	q2 := &QInt{arr: [2]int{30, 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setsInt(a, q)
	a.s[0] = s
	sink(q2.arr[0])
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	q := &QInt{arr: [2]int{30, 30}}
	q2 := &QInt{arr: [2]int{30, 30}}
	s, k := source(), 20
	_, _, _ = q2, s, k
	a := &AInt{}
	setsInt(a, q)
	a.s[0] = k
	sink(q.arr[0])
}

type QString struct{ arr [2]string }

type AString struct{ s []string }

func setsString(a *AString, q *QString) {rt.P("fixture.go:52:6 setsString")
	a.s = q.arr[:]
}

func flow_string() {rt.P("fixture.go:56:6 flow_string")
	q := &QString{arr: [2]string{"c30", "c30"}}
	q2 := &QString{arr: [2]string{"c30", "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setsString(a, q)
	a.s[0] = s
	sinkString(q.arr[0])
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	q := &QString{arr: [2]string{"c30", "c30"}}
	q2 := &QString{arr: [2]string{"c30", "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setsString(a, q)
	a.s[0] = s
	sinkString(q2.arr[0])
}

func ctrl2_string() {rt.P("fixture.go:78:6 ctrl2_string")
	q := &QString{arr: [2]string{"c30", "c30"}}
	q2 := &QString{arr: [2]string{"c30", "c30"}}
	s, k := sourceString(), "c20"
	_, _, _ = q2, s, k
	a := &AString{}
	setsString(a, q)
	a.s[0] = k
	sinkString(q.arr[0])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
