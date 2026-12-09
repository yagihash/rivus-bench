package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_comma_ok_value__xmod() {rt.P("app/fixture.go:14:6 flow_comma_ok_value__xmod")
	ctxS := source()
	carrier.CtxXmodE(ctxS)
}

func flow_comma_ok_key__xmod() {rt.P("app/fixture.go:19:6 flow_comma_ok_key__xmod")
	ctxS := source()
	carrier.CtxXmodI(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:24:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_comma_ok_value_string__xmod() {rt.P("app/fixture.go:29:6 flow_comma_ok_value_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSE(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:34:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_comma_ok_value__xmod": flow_comma_ok_value__xmod,
	"flow_comma_ok_key__xmod": flow_comma_ok_key__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_comma_ok_value_string__xmod": flow_comma_ok_value_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
}
