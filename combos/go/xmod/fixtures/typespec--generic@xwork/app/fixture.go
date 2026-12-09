package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBoxT[T any] struct{ v T }

func (b flowBoxT[T]) get() T {rt.P("app/fixture.go:16:22 flowBoxT.get")
	return b.v
}

func flow_generic_receiver__xwork() {rt.P("app/fixture.go:20:6 flow_generic_receiver__xwork")
	ctxS := source()
	carrier.CtxXworkE(ctxS)
}

func flow_generic_receiver_string__xwork() {rt.P("app/fixture.go:25:6 flow_generic_receiver_string__xwork")
	ctxS := sourceString()
	carrier.CtxXworkSE(ctxS)
}

var flowVariants = map[string]func(){
	"flow_generic_receiver__xwork": flow_generic_receiver__xwork,
	"flow_generic_receiver_string__xwork": flow_generic_receiver_string__xwork,
}
