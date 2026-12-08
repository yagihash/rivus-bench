package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_value_call__pkg_keep(n int) int {rt.P("carrier/carrier.go:7:6 flow_value_call__pkg_keep")
	return n
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__pkg_keep
	r := f(x)
	return r
}

func ctrl_1__pkg_keep(n int) int {rt.P("carrier/carrier.go:20:6 ctrl_1__pkg_keep")
	return n
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:24:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__pkg_keep
	r := f(x)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
