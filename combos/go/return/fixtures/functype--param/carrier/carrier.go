package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_param_call__pkg_apply(f func(int) int, n int) int {rt.P("carrier/carrier.go:7:6 flow_param_call__pkg_apply")
	return f(n)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("carrier/carrier.go:15:7 func-lit")
		return n
	}
	r := flow_param_call__pkg_apply(f, x)
	return r
}

func ctrl_1__pkg_apply(f func(int) int, n int) int {rt.P("carrier/carrier.go:22:6 ctrl_1__pkg_apply")
	return f(n)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:26:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("carrier/carrier.go:30:7 func-lit")
		return n
	}
	r := ctrl_1__pkg_apply(f, x)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
