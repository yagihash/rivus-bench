package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_call_first__pkg(a, b int) int {rt.P("carrier/carrier.go:7:6 flowPickflow_call_first__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__pkg(x, y)
	return r
}

func flowPickctrl_1__pkg(a, b int) int {rt.P("carrier/carrier.go:23:6 flowPickctrl_1__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:30:6 CtxPkgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__pkg(x, y)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
