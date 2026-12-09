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

func flow_generic_receiver__xmod() {rt.P("app/fixture.go:20:6 flow_generic_receiver__xmod")
	ctxS := source()
	carrier.CtxXmodE(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:25:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_generic_receiver_string__xmod() {rt.P("app/fixture.go:30:6 flow_generic_receiver_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSE(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:35:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_generic_receiver__xmod": flow_generic_receiver__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_generic_receiver_string__xmod": flow_generic_receiver_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
}
