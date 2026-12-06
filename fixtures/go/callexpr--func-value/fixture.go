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

func flowPickflow_value_first(a, b int) int {rt.P("fixture.go:75:6 flowPickflow_value_first")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first() {rt.P("fixture.go:82:6 flow_value_first")
	f := flowPickflow_value_first
	x := source()
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_second(a, b int) int {rt.P("fixture.go:92:6 flowPickflow_value_second")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_second() {rt.P("fixture.go:99:6 flow_value_second")
	f := flowPickflow_value_second
	x := 10
	y := source()
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first_string(a, b string) string {rt.P("fixture.go:109:6 flowPickflow_value_first_string")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first_string() {rt.P("fixture.go:116:6 flow_value_first_string")
	f := flowPickflow_value_first_string
	x := sourceString()
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickflow_value_second_string(a, b string) string {rt.P("fixture.go:126:6 flowPickflow_value_second_string")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_second_string() {rt.P("fixture.go:133:6 flow_value_second_string")
	f := flowPickflow_value_second_string
	x := "c10"
	y := sourceString()
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickctrl_1(a, b int) int {rt.P("fixture.go:143:6 flowPickctrl_1")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1() {rt.P("fixture.go:150:6 ctrl_1")
	f := flowPickctrl_1
	x := 10
	y := 20
	u := source()
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_2(a, b string) string {rt.P("fixture.go:160:6 flowPickctrl_2")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2() {rt.P("fixture.go:167:6 ctrl_2")
	f := flowPickctrl_2
	x := "c10"
	y := "c20"
	u := sourceString()
	_ = u
	r := f(x, y)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_value_first": flow_value_first,
	"flow_value_second": flow_value_second,
	"flow_value_first_string": flow_value_first_string,
	"flow_value_second_string": flow_value_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
