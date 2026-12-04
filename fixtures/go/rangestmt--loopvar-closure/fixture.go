package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Each iteration has its own i and v (Go 1.22); the body can change v, which the
// closure of the same iteration sees.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	var fs []func()
	for i, v := range []int{1, 2} {
		fs = append(fs, func() {rt.P("fixture.go:11:19 func-lit")
			rt.T(10 + i + v)
		})
		if rt.D() {
			v += 5
		}
	}
	for _, f := range fs {
		f()
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_loopvar_capture() {rt.P("fixture.go:26:6 flow_loopvar_capture")
	s := []int{source(), 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:30:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:38:6 ctrl_1")
	s := []int{10, source()}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:42:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_loopvar_capture": flow_loopvar_capture,
	"ctrl_1": ctrl_1,
}
