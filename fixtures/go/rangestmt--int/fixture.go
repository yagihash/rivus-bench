package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Every variant ranges over a value of K=2 elements (the map: see below). The body marks
// the iteration (10+i for the iteration at index i) and asks two decisions: the first
// can `continue`, the second can `break`, so both iterations and an early exit are
// explored. 2 decisions x K=2 iterations = 4 rt.D() calls per run (limit 6).
func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	for i := range 2 {
		rt.T(10 + i)
		if rt.D() {
			continue
		}
		rt.T(20 + i)
		if rt.D() {
			break
		}
		rt.T(30 + i)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_int_count() {rt.P("fixture.go:27:6 flow_int_count")
	var x int = source()
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:39:6 ctrl_1")
	var x int = 10
	n := x & 3
	u := source()
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_int_count": flow_int_count,
	"ctrl_1": ctrl_1,
}
