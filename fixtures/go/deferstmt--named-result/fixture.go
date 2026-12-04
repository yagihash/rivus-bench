package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// return 3 sets n to 3, then the deferred closure doubles it: the caller sees 6, or 8
// after the return 4 path. The mark 10+r shows the value the caller got.
func fixture() {rt.P("fixture.go:7:6 fixture")
	r := result()
	rt.T(10 + r)
}

func result() (n int) {rt.P("fixture.go:12:6 result")
	rt.T(1)
	defer func() {rt.P("fixture.go:14:8 func-lit")
		n *= 2
		rt.T(5)
	}(); defer rt.S(14)
	n = 1
	if rt.D() {
		rt.T(2)
		return 3
	}
	rt.T(3)
	return 4
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowNamed(a int) (r int) {rt.P("fixture.go:29:6 flowNamed")
	defer func() {rt.P("fixture.go:30:8 func-lit")
		r += a
	}(); defer rt.S(30)
	return 0
}

func flow_defer_result() {rt.P("fixture.go:36:6 flow_defer_result")
	a := source()
	u := 20
	_ = u
	r := flowNamed(a)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:44:6 ctrl_1")
	a := 10
	u := source()
	_ = u
	r := flowNamed(a)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_defer_result": flow_defer_result,
	"ctrl_1": ctrl_1,
}
