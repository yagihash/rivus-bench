package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The index operand is evaluated once although xs[i]++ reads and writes the element.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	xs := []int{0, 0}
	xs[next()]++
	rt.T(10 + xs[1])
}

func next() int {rt.P("fixture.go:13:6 next")
	rt.T(2)
	return 1
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

var flowCalls int

func flowIdx() int {rt.P("fixture.go:22:6 flowIdx")
	flowCalls++
	return 0
}

func flow_step_once() {rt.P("fixture.go:27:6 flow_step_once")
	flowCalls = 0
	xs := []int{source()}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1() {rt.P("fixture.go:36:6 ctrl_1")
	flowCalls = 0
	xs := []int{10}
	y := source()
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

var flowVariants = map[string]func(){
	"flow_step_once": flow_step_once,
	"ctrl_1": ctrl_1,
}
