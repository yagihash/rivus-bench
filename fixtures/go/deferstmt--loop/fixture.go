package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// One call is deferred per iteration with that iteration's i; they run in reverse order
// at the function exit, after rt.T(9).
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	for i := 0; i < 3; i++ {
		rt.T(2)
		defer note(i); defer rt.S(11)
		if rt.D() {
			break
		}
	}
	rt.T(9)
}

func note(n int) {rt.P("fixture.go:19:6 note")
	rt.T(10 + n)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowStore(p *int, v int) {rt.P("fixture.go:25:6 flowStore")
	*p = v
}

    func flowLoop(p *int, xs [2]int) {rt.P("fixture.go:29:10 flowLoop")
    	for i := 0; i < 2; i++ {
    		defer flowStore(p, xs[i]); defer rt.S(31)
    	}
    }

func flow_defer_lifo() {rt.P("fixture.go:35:6 flow_defer_lifo")
	x := 0
	a := source()
	b := 20
	flowLoop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1() {rt.P("fixture.go:43:6 ctrl_1")
	x := 0
	a := 10
	b := source()
	flowLoop(&x, [2]int{a, b})
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_defer_lifo": flow_defer_lifo,
	"ctrl_1": ctrl_1,
}
