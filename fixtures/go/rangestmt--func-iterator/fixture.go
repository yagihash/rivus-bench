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

func flowSeqflow_iterator_yield(n int) func(func(int) bool) {rt.P("fixture.go:33:6 flowSeqflow_iterator_yield")
	return func(yield func(int) bool) {rt.P("fixture.go:34:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield() {rt.P("fixture.go:39:6 flow_iterator_yield")
	x := source()
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield(x) {rt.PB("fixture.go:44:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield_string(n string) func(func(string) bool) {rt.P("fixture.go:50:6 flowSeqflow_iterator_yield_string")
	return func(yield func(string) bool) {rt.P("fixture.go:51:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield_string() {rt.P("fixture.go:56:6 flow_iterator_yield_string")
	x := sourceString()
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string(x) {rt.PB("fixture.go:61:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqctrl_1(n int) func(func(int) bool) {rt.P("fixture.go:67:6 flowSeqctrl_1")
	return func(yield func(int) bool) {rt.P("fixture.go:68:9 func-lit")
		yield(n)
	}
}

func ctrl_1() {rt.P("fixture.go:73:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	r := 0
	for v := range flowSeqctrl_1(x) {rt.PB("fixture.go:78:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_2(n string) func(func(string) bool) {rt.P("fixture.go:84:6 flowSeqctrl_2")
	return func(yield func(string) bool) {rt.P("fixture.go:85:9 func-lit")
		yield(n)
	}
}

func ctrl_2() {rt.P("fixture.go:90:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	r := ""
	for v := range flowSeqctrl_2(x) {rt.PB("fixture.go:95:2 range-body")
		r = v
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield": flow_iterator_yield,
	"flow_iterator_yield_string": flow_iterator_yield_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
