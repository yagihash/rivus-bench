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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__pkg(x, y)
	sink(r)
}

func flowPickctrl_1__pkg(a, b int) int {rt.P("carrier/carrier.go:23:6 flowPickctrl_1__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:30:6 CtxPkgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__pkg(x, y)
	sink(r)
}

func flowPickflow_call_first_string__pkg(a, b string) string {rt.P("carrier/carrier.go:39:6 flowPickflow_call_first_string__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:46:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__pkg(x, y)
	sinkString(r)
}

func flowPickctrl_2__pkg(a, b string) string {rt.P("carrier/carrier.go:55:6 flowPickctrl_2__pkg")
	if rt.D() {
		return b
	}
	return a
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:62:6 CtxPkgSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__pkg(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
