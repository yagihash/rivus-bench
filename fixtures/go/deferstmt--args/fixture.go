package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// The deferred call note(x) takes x when the defer statement runs (1); the closure reads
// x when the function exits (2 or 3).
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	x := 1
	defer note(x); defer rt.S(10)
	defer func() {rt.P("fixture.go:11:8 func-lit")
		rt.T(10 + x)
	}(); defer rt.S(11)
	x = 2
	if rt.D() {
		x = 3
	}
	rt.T(2)
}

func note(n int) {rt.P("fixture.go:21:6 note")
	rt.T(10 + n)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowStore(p *int, v int) {rt.P("fixture.go:27:6 flowStore")
	*p = v
}

    func flowArgs(p *int, x, y int) {rt.P("fixture.go:31:10 flowArgs")
    	defer flowStore(p, x); defer rt.S(32)
    	x = y
    }

func flow_defer_args_at_statement() {rt.P("fixture.go:36:6 flow_defer_args_at_statement")
	x := 0
	a := source()
	b := 20
	flowArgs(&x, a, b)
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:44:6 ctrl_1")
	x := 0
	a := 10
	b := source()
	flowArgs(&x, a, b)
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_defer_args_at_statement": flow_defer_args_at_statement,
	"ctrl_1": ctrl_1,
}
