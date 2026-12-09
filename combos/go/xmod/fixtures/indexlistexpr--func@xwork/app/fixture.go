package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("app/fixture.go:14:6 flowApply")
	return f(a)
}

func flow_generic_call__xwork() {rt.P("app/fixture.go:18:6 flow_generic_call__xwork")
	ctxS := source()
	carrier.CtxXworkE(ctxS)
}

func flow_generic_call_string__xwork() {rt.P("app/fixture.go:23:6 flow_generic_call_string__xwork")
	ctxS := sourceString()
	carrier.CtxXworkSE(ctxS)
}

var flowVariants = map[string]func(){
	"flow_generic_call__xwork": flow_generic_call__xwork,
	"flow_generic_call_string__xwork": flow_generic_call_string__xwork,
}
