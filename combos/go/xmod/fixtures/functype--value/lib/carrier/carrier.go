package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_value_call__xmod_keep(n int) int {rt.P("lib/carrier/carrier.go:7:6 flow_value_call__xmod_keep")
	return n
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__xmod_keep
	r := f(x)
	sink(r)
}

func ctrl_1__xmod_keep(n int) int {rt.P("lib/carrier/carrier.go:20:6 ctrl_1__xmod_keep")
	return n
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__xmod_keep
	r := f(x)
	sink(r)
}

func flow_value_call_string__xmod_keep(n string) string {rt.P("lib/carrier/carrier.go:33:6 flow_value_call_string__xmod_keep")
	return n
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__xmod_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__xmod_keep(n string) string {rt.P("lib/carrier/carrier.go:46:6 ctrl_2__xmod_keep")
	return n
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:50:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__xmod_keep
	r := f(x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
