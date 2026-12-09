package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_receive_next__xwork() {rt.P("app/fixture.go:14:6 flow_receive_next__xwork")
	ctxS := source()
	carrier.CtxXworkE(ctxS)
}

func flow_receive_next_string__xwork() {rt.P("app/fixture.go:19:6 flow_receive_next_string__xwork")
	ctxS := sourceString()
	carrier.CtxXworkSE(ctxS)
}

var flowVariants = map[string]func(){
	"flow_receive_next__xwork": flow_receive_next__xwork,
	"flow_receive_next_string__xwork": flow_receive_next_string__xwork,
}
