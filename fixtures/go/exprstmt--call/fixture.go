package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A call used as a statement: the result is dropped, the call still runs.
func fixture() {rt.P("fixture.go:6:6 fixture")
	rt.T(1)
	work(1)
	if rt.D() {
		work(2)
	}
	rt.T(9)
}

func work(n int) int {rt.P("fixture.go:15:6 work")
	rt.T(10 + n)
	return n
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowWork(p *int, v int) int {rt.P("fixture.go:22:6 flowWork")
	*p = v
	return v
}

func flow_call_effect() {rt.P("fixture.go:27:6 flow_call_effect")
	x := 0
	a := source()
	u := 20
	_ = u
	flowWork(&x, a)
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:36:6 ctrl_1")
	x := 0
	a := 10
	u := source()
	_ = u
	flowWork(&x, a)
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_call_effect": flow_call_effect,
	"ctrl_1": ctrl_1,
}
