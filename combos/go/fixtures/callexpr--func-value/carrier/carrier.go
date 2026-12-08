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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	f := flowPickflow_value_first__pkg
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_1__pkg(a, b int) int {rt.P("carrier/carrier.go:24:6 flowPickctrl_1__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	f := flowPickctrl_1__pkg
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first_string__pkg(a, b string) string {rt.P("carrier/carrier.go:41:6 flowPickflow_value_first_string__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:48:6 CtxPkgSE")
	f := flowPickflow_value_first_string__pkg
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickctrl_2__pkg(a, b string) string {rt.P("carrier/carrier.go:58:6 flowPickctrl_2__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:65:6 CtxPkgSC")
	f := flowPickctrl_2__pkg
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
