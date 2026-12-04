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
	// The extra arguments are packed into a slice, none gives nil; xs... passes the slice itself.
	a := sum()
	b := sum(1, 2)
	xs := []int{3, 4}
	if rt.D() {
		xs = nil
	}
	c := sum(xs...)
	rt.T(100 + a)
	rt.T(100 + b)
	rt.T(100 + c)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSum(xs ...int) int {rt.P("fixture.go:76:6 flowSum")
	return xs[0] - xs[1]
}

func flow_variadic_first() {rt.P("fixture.go:80:6 flow_variadic_first")
	x := source()
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSum(x, y)
	if rt.D() {
		r = flowSum(s...)
	}
	sink(r)
}

func flow_variadic_second() {rt.P("fixture.go:93:6 flow_variadic_second")
	x := 10
	y := source()
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSum(x, y)
	if rt.D() {
		r = flowSum(s...)
	}
	sink(r)
}

func flow_variadic_spread() {rt.P("fixture.go:106:6 flow_variadic_spread")
	x := 10
	y := 20
	s := []int{source(), 0}
	u := 40
	_ = u
	r := flowSum(x, y)
	if rt.D() {
		r = flowSum(s...)
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:119:6 ctrl_1")
	x := 10
	y := 20
	s := []int{30, 0}
	u := source()
	_ = u
	r := flowSum(x, y)
	if rt.D() {
		r = flowSum(s...)
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_variadic_first": flow_variadic_first,
	"flow_variadic_second": flow_variadic_second,
	"flow_variadic_spread": flow_variadic_spread,
	"ctrl_1": ctrl_1,
}
