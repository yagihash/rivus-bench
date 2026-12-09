package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_call_first__xmod(a, b int) int {rt.P("lib/carrier/carrier.go:7:6 flowPickflow_call_first__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__xmod(x, y)
	sink(r)
}

func flowPickctrl_1__xmod(a, b int) int {rt.P("lib/carrier/carrier.go:23:6 flowPickctrl_1__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:30:6 CtxXmodC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__xmod(x, y)
	sink(r)
}

func flowPickflow_call_first_string__xmod(a, b string) string {rt.P("lib/carrier/carrier.go:39:6 flowPickflow_call_first_string__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:46:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__xmod(x, y)
	sinkString(r)
}

func flowPickctrl_2__xmod(a, b string) string {rt.P("lib/carrier/carrier.go:55:6 flowPickctrl_2__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:62:6 CtxXmodSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__xmod(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
