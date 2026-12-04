package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	defer note(1); defer rt.S(7)
	defer func() {rt.P("fixture.go:8:8 func-lit")
		rt.T(5)
	}(); defer rt.S(8)
	if rt.D() {
		defer other(); defer rt.S(12)
	}
	rt.T(2)
	if rt.D() {
		rt.T(3)
		return
	}
	rt.T(4)
}

func note(n int) {rt.P("fixture.go:22:6 note")
	rt.T(10 + n)
}

func other() {rt.P("fixture.go:26:6 other")
	rt.T(20)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowStore(p *int, v int) {rt.P("fixture.go:32:6 flowStore")
	*p = v
}

    func flowRun(p *int, v int) {rt.P("fixture.go:36:10 flowRun")
    	defer flowStore(p, v); defer rt.S(37)
    }

func flow_defer_call() {rt.P("fixture.go:40:6 flow_defer_call")
	x := 0
	a := source()
	u := 20
	_ = u
	flowRun(&x, a)
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:49:6 ctrl_1")
	x := 0
	a := 10
	u := source()
	_ = u
	flowRun(&x, a)
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_defer_call": flow_defer_call,
	"ctrl_1": ctrl_1,
}
