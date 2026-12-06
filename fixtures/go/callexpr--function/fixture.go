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

func flowPickflow_call_first(a, b int) int {rt.P("fixture.go:74:6 flowPickflow_call_first")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first() {rt.P("fixture.go:81:6 flow_call_first")
	x := source()
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first(x, y)
	sink(r)
}

func flowPickflow_call_second(a, b int) int {rt.P("fixture.go:90:6 flowPickflow_call_second")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_second() {rt.P("fixture.go:97:6 flow_call_second")
	x := 10
	y := source()
	u := 30
	_ = u
	r := flowPickflow_call_second(x, y)
	sink(r)
}

func flowPickflow_call_first_string(a, b string) string {rt.P("fixture.go:106:6 flowPickflow_call_first_string")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first_string() {rt.P("fixture.go:113:6 flow_call_first_string")
	x := sourceString()
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string(x, y)
	sinkString(r)
}

func flowPickflow_call_second_string(a, b string) string {rt.P("fixture.go:122:6 flowPickflow_call_second_string")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_second_string() {rt.P("fixture.go:129:6 flow_call_second_string")
	x := "c10"
	y := sourceString()
	u := "c30"
	_ = u
	r := flowPickflow_call_second_string(x, y)
	sinkString(r)
}

func flowPickctrl_1(a, b int) int {rt.P("fixture.go:138:6 flowPickctrl_1")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1() {rt.P("fixture.go:145:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	r := flowPickctrl_1(x, y)
	sink(r)
}

func flowPickctrl_2(a, b string) string {rt.P("fixture.go:154:6 flowPickctrl_2")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2() {rt.P("fixture.go:161:6 ctrl_2")
	x := "c10"
	y := "c20"
	u := sourceString()
	_ = u
	r := flowPickctrl_2(x, y)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_call_first": flow_call_first,
	"flow_call_second": flow_call_second,
	"flow_call_first_string": flow_call_first_string,
	"flow_call_second_string": flow_call_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
