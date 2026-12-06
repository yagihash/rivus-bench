package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// One var declaration with several specs: each initializer runs once, in dependency order
// (second reads first), and the spec without a call runs nothing.
var (
	first  = initFirst()
	second = initSecond(first)
	third  = 3
)

func initFirst() int {rt.P("fixture.go:13:6 initFirst")
	rt.T(1)
	return 1
}

func initSecond(n int) int {rt.P("fixture.go:18:6 initSecond")
	rt.T(2)
	return n + 1
}

func fixture() {rt.P("fixture.go:23:6 fixture")
	rt.T(3)
	if rt.D() {
		rt.T(10 + second + third)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_group_first() {rt.P("fixture.go:33:6 flow_group_first")
	var (
		a = source()
		b = 20
	)
	u := 30
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sink(r)
}

func flow_group_second() {rt.P("fixture.go:47:6 flow_group_second")
	var (
		a = 10
		b = source()
	)
	u := 30
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sink(r)
}

func flow_group_first_string() {rt.P("fixture.go:61:6 flow_group_first_string")
	var (
		a = sourceString()
		b = "c20"
	)
	u := "c30"
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sinkString(r)
}

func flow_group_second_string() {rt.P("fixture.go:75:6 flow_group_second_string")
	var (
		a = "c10"
		b = sourceString()
	)
	u := "c30"
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:89:6 ctrl_1")
	var (
		a = 10
		b = 20
	)
	u := source()
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:103:6 ctrl_2")
	var (
		a = "c10"
		b = "c20"
	)
	u := sourceString()
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_group_first": flow_group_first,
	"flow_group_second": flow_group_second,
	"flow_group_first_string": flow_group_first_string,
	"flow_group_second_string": flow_group_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
