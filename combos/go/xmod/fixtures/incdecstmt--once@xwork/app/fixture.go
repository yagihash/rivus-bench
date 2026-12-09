package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

var flowCalls int

func flowIdx() int {rt.P("app/fixture.go:16:6 flowIdx")
	flowCalls++
	return 0
}

func flow_step_once__xwork() {rt.P("app/fixture.go:21:6 flow_step_once__xwork")
	ctxS := source()
	carrier.CtxXworkE(ctxS)
}

var flowVariants = map[string]func(){
	"flow_step_once__xwork": flow_step_once__xwork,
}
