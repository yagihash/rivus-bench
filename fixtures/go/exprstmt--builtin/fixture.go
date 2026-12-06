package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Only some builtins may stand as statements: delete changes the map, panic leaves the function.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	m := map[string]int{"k": 1}
	delete(m, "k")
	rt.T(10 + len(m))
	if rt.D() {
		panic("boom")
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_delete_rest() {rt.P("fixture.go:19:6 flow_delete_rest")
	m := map[int]int{0: 10, 1: source()}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest_string() {rt.P("fixture.go:26:6 flow_delete_rest_string")
	m := map[int]string{0: "c10", 1: sourceString()}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:33:6 ctrl_1")
	m := map[int]int{0: source(), 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:40:6 ctrl_2")
	m := map[int]string{0: sourceString(), 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_delete_rest": flow_delete_rest,
	"flow_delete_rest_string": flow_delete_rest_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
