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

func flow_generic_call__xmod() {rt.P("app/fixture.go:18:6 flow_generic_call__xmod")
	ctxS := source()
	carrier.CtxXmodE(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:23:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_generic_call_string__xmod() {rt.P("app/fixture.go:28:6 flow_generic_call_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSE(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:33:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_generic_call__xmod": flow_generic_call__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_generic_call_string__xmod": flow_generic_call_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
}
