package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_return_named__xmod(a, b int) (r int) {rt.P("lib/carrier/carrier.go:7:6 flowPickflow_return_named__xmod")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__xmod(x, y)
	sink(r)
}

func flowPickctrl_1__xmod(a, b int) (r int) {rt.P("lib/carrier/carrier.go:24:6 flowPickctrl_1__xmod")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:32:6 CtxXmodC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__xmod(x, y)
	sink(r)
}

func flowPickflow_return_named_string__xmod(a, b string) (r string) {rt.P("lib/carrier/carrier.go:41:6 flowPickflow_return_named_string__xmod")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__xmod(x, y)
	sinkString(r)
}

func flowPickctrl_2__xmod(a, b string) (r string) {rt.P("lib/carrier/carrier.go:58:6 flowPickctrl_2__xmod")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:66:6 CtxXmodSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__xmod(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
