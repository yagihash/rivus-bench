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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__pkg(x, y)
	sink(r)
}

func flowPickctrl_1__pkg(a, b int) (r int) {rt.P("carrier/carrier.go:24:6 flowPickctrl_1__pkg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:32:6 CtxPkgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__pkg(x, y)
	sink(r)
}

func flowPickflow_return_named_string__pkg(a, b string) (r string) {rt.P("carrier/carrier.go:41:6 flowPickflow_return_named_string__pkg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:49:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__pkg(x, y)
	sinkString(r)
}

func flowPickctrl_2__pkg(a, b string) (r string) {rt.P("carrier/carrier.go:58:6 flowPickctrl_2__pkg")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:66:6 CtxPkgSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__pkg(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
