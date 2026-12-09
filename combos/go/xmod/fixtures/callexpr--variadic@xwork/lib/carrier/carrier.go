package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSumflow_variadic_first__xwork(xs ...int) int {rt.P("lib/carrier/carrier.go:7:6 flowSumflow_variadic_first__xwork")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXworkE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__xwork(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__xwork(s...)
	}
	sink(r)
}

func flowSumflow_variadic_first_string__xwork(xs ...string) string {rt.P("lib/carrier/carrier.go:27:6 flowSumflow_variadic_first_string__xwork")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:34:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__xwork(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__xwork(s...)
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
