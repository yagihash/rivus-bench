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

func flowSumflow_variadic_first(xs ...int) int {rt.P("fixture.go:76:6 flowSumflow_variadic_first")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first() {rt.P("fixture.go:83:6 flow_variadic_first")
	x := source()
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first(s...)
	}
	sink(r)
}

func flowSumflow_variadic_second(xs ...int) int {rt.P("fixture.go:96:6 flowSumflow_variadic_second")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_second() {rt.P("fixture.go:103:6 flow_variadic_second")
	x := 10
	y := source()
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_second(x, y)
	if rt.D() {
		r = flowSumflow_variadic_second(s...)
	}
	sink(r)
}

func flowSumflow_variadic_spread(xs ...int) int {rt.P("fixture.go:116:6 flowSumflow_variadic_spread")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_spread() {rt.P("fixture.go:123:6 flow_variadic_spread")
	x := 10
	y := 20
	s := []int{source(), 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_spread(x, y)
	if rt.D() {
		r = flowSumflow_variadic_spread(s...)
	}
	sink(r)
}

func flowSumflow_variadic_first_string(xs ...string) string {rt.P("fixture.go:136:6 flowSumflow_variadic_first_string")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first_string() {rt.P("fixture.go:143:6 flow_variadic_first_string")
	x := sourceString()
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string(s...)
	}
	sinkString(r)
}

func flowSumflow_variadic_second_string(xs ...string) string {rt.P("fixture.go:156:6 flowSumflow_variadic_second_string")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_second_string() {rt.P("fixture.go:163:6 flow_variadic_second_string")
	x := "c10"
	y := sourceString()
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_second_string(x, y)
	if rt.D() {
		r = flowSumflow_variadic_second_string(s...)
	}
	sinkString(r)
}

func flowSumflow_variadic_spread_string(xs ...string) string {rt.P("fixture.go:176:6 flowSumflow_variadic_spread_string")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_spread_string() {rt.P("fixture.go:183:6 flow_variadic_spread_string")
	x := "c10"
	y := "c20"
	s := []string{sourceString(), ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_spread_string(x, y)
	if rt.D() {
		r = flowSumflow_variadic_spread_string(s...)
	}
	sinkString(r)
}

func flowSumctrl_1(xs ...int) int {rt.P("fixture.go:196:6 flowSumctrl_1")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1() {rt.P("fixture.go:203:6 ctrl_1")
	x := 10
	y := 20
	s := []int{30, 0}
	u := source()
	_ = u
	r := flowSumctrl_1(x, y)
	if rt.D() {
		r = flowSumctrl_1(s...)
	}
	sink(r)
}

func flowSumctrl_2(xs ...string) string {rt.P("fixture.go:216:6 flowSumctrl_2")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_2() {rt.P("fixture.go:223:6 ctrl_2")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := sourceString()
	_ = u
	r := flowSumctrl_2(x, y)
	if rt.D() {
		r = flowSumctrl_2(s...)
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_variadic_first": flow_variadic_first,
	"flow_variadic_second": flow_variadic_second,
	"flow_variadic_spread": flow_variadic_spread,
	"flow_variadic_first_string": flow_variadic_first_string,
	"flow_variadic_second_string": flow_variadic_second_string,
	"flow_variadic_spread_string": flow_variadic_spread_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
