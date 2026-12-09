package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indexfunc_predicate__xmod() {rt.P("app/fixture.go:14:6 flow_indexfunc_predicate__xmod")
	ctxS := source()
	carrier.CtxXmodI(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:19:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_indexfunc_predicate_string__xmod() {rt.P("app/fixture.go:24:6 flow_indexfunc_predicate_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSI(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:29:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_indexfunc_predicate__xmod": flow_indexfunc_predicate__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_indexfunc_predicate_string__xmod": flow_indexfunc_predicate_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
}
