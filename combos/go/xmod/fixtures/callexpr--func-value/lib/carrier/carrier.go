package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_value_first__xmod(a, b int) int {rt.P("lib/carrier/carrier.go:7:6 flowPickflow_value_first__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	f := flowPickflow_value_first__xmod
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_1__xmod(a, b int) int {rt.P("lib/carrier/carrier.go:24:6 flowPickctrl_1__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodC")
	f := flowPickctrl_1__xmod
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first_string__xmod(a, b string) string {rt.P("lib/carrier/carrier.go:41:6 flowPickflow_value_first_string__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:48:6 CtxXmodSE")
	f := flowPickflow_value_first_string__xmod
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickctrl_2__xmod(a, b string) string {rt.P("lib/carrier/carrier.go:58:6 flowPickctrl_2__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:65:6 CtxXmodSC")
	f := flowPickctrl_2__xmod
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
