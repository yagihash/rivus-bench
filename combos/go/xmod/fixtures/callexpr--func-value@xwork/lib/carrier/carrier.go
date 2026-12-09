package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_value_first__xwork(a, b int) int {rt.P("lib/carrier/carrier.go:7:6 flowPickflow_value_first__xwork")
	if rt.D() {
		return b
	}
	return a
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXworkE")
	f := flowPickflow_value_first__xwork
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first_string__xwork(a, b string) string {rt.P("lib/carrier/carrier.go:24:6 flowPickflow_value_first_string__xwork")
	if rt.D() {
		return b
	}
	return a
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXworkSE")
	f := flowPickflow_value_first_string__xwork
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
