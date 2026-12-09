package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_search_predicate__xmod() {rt.P("app/fixture.go:14:6 flow_search_predicate__xmod")
	ctxS := source()
	carrier.CtxXmodI(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:19:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_search_predicate__xmod": flow_search_predicate__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
}
