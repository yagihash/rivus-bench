package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_return_named__xwork(a, b int) (r int) {rt.P("lib/carrier/carrier.go:7:6 flowPickflow_return_named__xwork")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXworkE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__xwork(x, y)
	sink(r)
}

func flowPickflow_return_named_string__xwork(a, b string) (r string) {rt.P("lib/carrier/carrier.go:24:6 flowPickflow_return_named_string__xwork")
	r = a
	if rt.D() {
		return b
	}
	return
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:32:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__xwork(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
