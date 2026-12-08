package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_value_call__pkg_keep(n int) int {rt.P("carrier/carrier.go:7:6 flow_value_call__pkg_keep")
	return n
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__pkg_keep
	r := f(x)
	sink(r)
}

func ctrl_1__pkg_keep(n int) int {rt.P("carrier/carrier.go:20:6 ctrl_1__pkg_keep")
	return n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:24:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__pkg_keep
	r := f(x)
	sink(r)
}

func flow_value_call_string__pkg_keep(n string) string {rt.P("carrier/carrier.go:33:6 flow_value_call_string__pkg_keep")
	return n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__pkg_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__pkg_keep(n string) string {rt.P("carrier/carrier.go:46:6 ctrl_2__pkg_keep")
	return n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:50:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__pkg_keep
	r := f(x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
