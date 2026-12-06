package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	// Each iteration has its own i (Go 1.22). The i++ in the body changes the copy that
	// the closure of this iteration captured, so the closure sees it.
	var fs []func()
	for i := 0; i < 3; i++ {
		fs = append(fs, func() {rt.P("fixture.go:11:19 func-lit")
			rt.T(10 + i)
		})
		if rt.D() {
			i++
		}
	}
	for _, f := range fs {
		f()
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_loopvar_first() {rt.P("fixture.go:26:6 flow_loopvar_first")
	var fs []func() int
	for i, v := 0, source(); i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:29:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first_string() {rt.P("fixture.go:37:6 flow_loopvar_first_string")
	var fs []func() string
	for i, v := 0, sourceString(); i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:40:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:48:6 ctrl_1")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, source() {
		fs = append(fs, func() int {rt.P("fixture.go:51:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:59:6 ctrl_2")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, sourceString() {
		fs = append(fs, func() string {rt.P("fixture.go:62:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_loopvar_first": flow_loopvar_first,
	"flow_loopvar_first_string": flow_loopvar_first_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
