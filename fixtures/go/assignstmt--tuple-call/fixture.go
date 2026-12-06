package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A call that returns several values is the whole right-hand side; _ drops one.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	n, ok := pick()
	rt.T(10 + n)
	_, ok = pick()
	if ok {
		rt.T(2)
	}
	rt.T(9)
}

func pick() (int, bool) {rt.P("fixture.go:17:6 pick")
	if rt.D() {
		return 1, true
	}
	return 2, false
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tuple_second_pair(p, q int) (int, int) {rt.P("fixture.go:26:6 flow_tuple_second_pair")
	return q, p
}

func flow_tuple_second() {rt.P("fixture.go:30:6 flow_tuple_second")
	p := 10
	q := source()
	u := 30
	_ = u
	a, b := flow_tuple_second_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second_string_pair(p, q string) (string, string) {rt.P("fixture.go:40:6 flow_tuple_second_string_pair")
	return q, p
}

func flow_tuple_second_string() {rt.P("fixture.go:44:6 flow_tuple_second_string")
	p := "c10"
	q := sourceString()
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string_pair(p, q)
	_ = b
	sinkString(a)
}

func ctrl_1_pair(p, q int) (int, int) {rt.P("fixture.go:54:6 ctrl_1_pair")
	return q, p
}

func ctrl_1() {rt.P("fixture.go:58:6 ctrl_1")
	p := source()
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_2_pair(p, q string) (string, string) {rt.P("fixture.go:68:6 ctrl_2_pair")
	return q, p
}

func ctrl_2() {rt.P("fixture.go:72:6 ctrl_2")
	p := sourceString()
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2_pair(p, q)
	_ = b
	sinkString(a)
}

var flowVariants = map[string]func(){
	"flow_tuple_second": flow_tuple_second,
	"flow_tuple_second_string": flow_tuple_second_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
