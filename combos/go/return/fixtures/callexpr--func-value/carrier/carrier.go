package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_value_first__pkg(a, b int) int {rt.P("carrier/carrier.go:7:6 flowPickflow_value_first__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	f := flowPickflow_value_first__pkg
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	return r
}

func flowPickctrl_1__pkg(a, b int) int {rt.P("carrier/carrier.go:24:6 flowPickctrl_1__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	f := flowPickctrl_1__pkg
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
