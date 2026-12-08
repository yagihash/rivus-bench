package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_return_named__pkg(a, b int) (r int) {rt.P("carrier/carrier.go:7:6 flowPickflow_return_named__pkg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__pkg(x, y)
	return r
}

func flowPickctrl_1__pkg(a, b int) (r int) {rt.P("carrier/carrier.go:24:6 flowPickctrl_1__pkg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:32:6 CtxPkgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__pkg(x, y)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
