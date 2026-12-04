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
	// The callee is whatever function the variable holds.
	f := one
	if rt.D() {
		f = two
	}
	n := f(1)
	rt.T(100 + n)
	g := two
	m := g(n)
	rt.T(100 + m)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSub(a, b int) int {rt.P("fixture.go:75:6 flowSub")
	return a - b
}

func flow_value_first() {rt.P("fixture.go:79:6 flow_value_first")
	f := flowSub
	x := source()
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_second() {rt.P("fixture.go:89:6 flow_value_second")
	f := flowSub
	x := 10
	y := source()
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:99:6 ctrl_1")
	f := flowSub
	x := 10
	y := 20
	u := source()
	_ = u
	r := f(x, y)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_value_first": flow_value_first,
	"flow_value_second": flow_value_second,
	"ctrl_1": ctrl_1,
}
