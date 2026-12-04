package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	for v := range numbers {rt.PB("fixture.go:7:2 range-body")
		rt.T(10 + v)
		if rt.D() {
			rt.T(3)
			break
		}
		rt.T(4)
	}
	rt.T(9)
}

func numbers(yield func(int) bool) {rt.P("fixture.go:18:6 numbers")
	rt.T(20)
	for i := 1; i <= 2; i++ {
		rt.T(21)
		if !yield(i) {
			rt.T(22)
			return
		}
		rt.T(23)
	}
	rt.T(24)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSeq(n int) func(func(int) bool) {rt.P("fixture.go:33:6 flowSeq")
	return func(yield func(int) bool) {rt.P("fixture.go:34:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield() {rt.P("fixture.go:39:6 flow_iterator_yield")
	x := source()
	u := 20
	_ = u
	r := 0
	for v := range flowSeq(x) {rt.PB("fixture.go:44:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:50:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	r := 0
	for v := range flowSeq(x) {rt.PB("fixture.go:55:2 range-body")
		r = v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield": flow_iterator_yield,
	"ctrl_1": ctrl_1,
}
