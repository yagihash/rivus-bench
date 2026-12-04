package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type T struct {
	n int
}

func (t T) Get() int {rt.P("fixture.go:9:12 T.Get")
	rt.T(5)
	return t.n
}

func (t *T) Inc() {rt.P("fixture.go:14:13 T.Inc")
	rt.T(6)
	t.n++
}

type Shape interface {
	Area() int
}

type Sq struct{}

func (Sq) Area() int {rt.P("fixture.go:25:11 Sq.Area")
	rt.T(7)
	return 4
}

type Circle struct{}

func (Circle) Area() int {rt.P("fixture.go:32:15 Circle.Area")
	rt.T(8)
	return 3
}

type MyInt int

func one(n int) int {rt.P("fixture.go:39:6 one")
	rt.T(10)
	return n
}

func two(n int) int {rt.P("fixture.go:44:6 two")
	rt.T(11)
	return n + 1
}

func sum(xs ...int) int {rt.P("fixture.go:49:6 sum")
	rt.T(12)
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

func fixture() {rt.P("fixture.go:58:6 fixture")
	rt.T(1)
	t := T{1}
	// t.Inc() takes &t: a call with a pointer receiver on an addressable value.
	if rt.D() {
		t.Inc()
	}
	n := t.Get()
	rt.T(100 + n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc struct{ base int }

func (a flowAcc) add(n int) int {rt.P("fixture.go:74:18 flowAcc.add")
	return a.base + n
}

func flow_method_receiver() {rt.P("fixture.go:78:6 flow_method_receiver")
	acc := flowAcc{base: source()}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

func flow_method_arg() {rt.P("fixture.go:87:6 flow_method_arg")
	acc := flowAcc{base: 10}
	n := source()
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:96:6 ctrl_1")
	acc := flowAcc{base: 10}
	n := 20
	u := source()
	_ = u
	r := acc.add(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_method_receiver": flow_method_receiver,
	"flow_method_arg": flow_method_arg,
	"ctrl_1": ctrl_1,
}
