package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type P struct {
	X, Y int
}

func key(n int) int {rt.P("fixture.go:9:6 key")
	rt.T(5)
	return n
}

func val(n int) int {rt.P("fixture.go:14:6 val")
	rt.T(6)
	return n
}

func fixture() {rt.P("fixture.go:19:6 fixture")
	rt.T(1)
	// Both the key and the value of a map entry are expressions, evaluated in the order written.
	m := map[int]int{
		key(1):
			val(2),
		key(3):
			val(4),
	}
	if rt.D() {
		m[1] = 5
	}
	rt.T(10 + m[1])
	rt.T(10 + m[3])
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_value() {rt.P("fixture.go:38:6 flow_map_value")
	i := 20 & 1
	m := map[int]int{0: -5, 1: source()}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_key() {rt.P("fixture.go:50:6 flow_map_key")
	i := source() & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_value_string() {rt.P("fixture.go:62:6 flow_map_value_string")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: sourceString()}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func flow_map_key_string() {rt.P("fixture.go:74:6 flow_map_key_string")
	i := source() & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:86:6 ctrl_1")
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := source()
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:98:6 ctrl_2")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := sourceString()
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_map_value": flow_map_value,
	"flow_map_key": flow_map_key,
	"flow_map_value_string": flow_map_value_string,
	"flow_map_key_string": flow_map_key_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
