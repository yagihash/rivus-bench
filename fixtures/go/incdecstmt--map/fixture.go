package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// m[k]++ on a nil map reads zero and then panics on the store; on a map it counts.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	var m map[string]int
	if rt.D() {
		m = map[string]int{}
	}
	m["k"]++
	rt.T(10 + m["k"])
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_step_elem() {rt.P("fixture.go:18:6 flow_step_elem")
	m := map[int]int{0: source()}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1() {rt.P("fixture.go:26:6 ctrl_1")
	m := map[int]int{0: 10}
	y := source()
	_ = y
	m[0]++
	sink(m[0])
}

var flowVariants = map[string]func(){
	"flow_step_elem": flow_step_elem,
	"ctrl_1": ctrl_1,
}
