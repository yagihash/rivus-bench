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
	// The arguments are evaluated before the call, in the order written.
	a := one(1)
	b := two(
		one(a),
	)
	if rt.D() {
		b = one(b)
	}
	rt.T(100 + b)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSub(a, b int) int {rt.P("fixture.go:74:6 flowSub")
	return a - b
}

func flow_call_first() {rt.P("fixture.go:78:6 flow_call_first")
	x := source()
	y := 20
	u := 30
	_ = u
	r := flowSub(x, y)
	sink(r)
}

func flow_call_second() {rt.P("fixture.go:87:6 flow_call_second")
	x := 10
	y := source()
	u := 30
	_ = u
	r := flowSub(x, y)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:96:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	r := flowSub(x, y)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_call_first": flow_call_first,
	"flow_call_second": flow_call_second,
	"ctrl_1": ctrl_1,
}
