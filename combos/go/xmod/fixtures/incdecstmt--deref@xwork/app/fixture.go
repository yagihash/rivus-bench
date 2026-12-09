package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_step_deref__xwork() {rt.P("app/fixture.go:14:6 flow_step_deref__xwork")
	ctxS := source()
	carrier.CtxXworkE(ctxS)
}

var flowVariants = map[string]func(){
	"flow_step_deref__xwork": flow_step_deref__xwork,
}
