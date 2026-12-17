package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_method_receiver__xmod() {rt.P("app/fixture.go:14:6 flow_method_receiver__xmod")
	ctxS := source()
	carrier.CtxXmodE(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:19:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_method_receiver_string__xmod() {rt.P("app/fixture.go:24:6 flow_method_receiver_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSE(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:29:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

func flow_method_receiver__xmod_deep() {rt.P("app/fixture.go:34:6 flow_method_receiver__xmod_deep")
	ctxS := source()
	carrier.CtxXmodDeepE(ctxS)
}

func flow_method_receiver__xmod_method() {rt.P("app/fixture.go:39:6 flow_method_receiver__xmod_method")
	ctxS := source()
	carrier.ClientE{}.Open(ctxS)
}

func ctrl_1__xmod_deep() {rt.P("app/fixture.go:44:6 ctrl_1__xmod_deep")
	ctxS := source()
	carrier.CtxXmodDeepC(ctxS)
}

func ctrl_1__xmod_method() {rt.P("app/fixture.go:49:6 ctrl_1__xmod_method")
	ctxS := source()
	carrier.ClientC{}.Open(ctxS)
}

func flow_method_receiver_string__xmod_deep() {rt.P("app/fixture.go:54:6 flow_method_receiver_string__xmod_deep")
	ctxS := sourceString()
	carrier.CtxXmodDeepSE(ctxS)
}

func flow_method_receiver_string__xmod_method() {rt.P("app/fixture.go:59:6 flow_method_receiver_string__xmod_method")
	ctxS := sourceString()
	carrier.ClientSE{}.Open(ctxS)
}

func ctrl_2__xmod_deep() {rt.P("app/fixture.go:64:6 ctrl_2__xmod_deep")
	ctxS := sourceString()
	carrier.CtxXmodDeepSC(ctxS)
}

func ctrl_2__xmod_method() {rt.P("app/fixture.go:69:6 ctrl_2__xmod_method")
	ctxS := sourceString()
	carrier.ClientSC{}.Open(ctxS)
}

var flowVariants = map[string]func(){
	"flow_method_receiver__xmod": flow_method_receiver__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_method_receiver_string__xmod": flow_method_receiver_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
	"flow_method_receiver__xmod_deep": flow_method_receiver__xmod_deep,
	"flow_method_receiver__xmod_method": flow_method_receiver__xmod_method,
	"ctrl_1__xmod_deep": ctrl_1__xmod_deep,
	"ctrl_1__xmod_method": ctrl_1__xmod_method,
	"flow_method_receiver_string__xmod_deep": flow_method_receiver_string__xmod_deep,
	"flow_method_receiver_string__xmod_method": flow_method_receiver_string__xmod_method,
	"ctrl_2__xmod_deep": ctrl_2__xmod_deep,
	"ctrl_2__xmod_method": ctrl_2__xmod_method,
}
