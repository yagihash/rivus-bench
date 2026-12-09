package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSumflow_variadic_first__xmod(xs ...int) int {rt.P("lib/carrier/carrier.go:7:6 flowSumflow_variadic_first__xmod")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__xmod(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__xmod(s...)
	}
	sink(r)
}

func flowSumctrl_1__xmod(xs ...int) int {rt.P("lib/carrier/carrier.go:27:6 flowSumctrl_1__xmod")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:34:6 CtxXmodC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__xmod(x, y)
	if rt.D() {
		r = flowSumctrl_1__xmod(s...)
	}
	sink(r)
}

func flowSumflow_variadic_first_string__xmod(xs ...string) string {rt.P("lib/carrier/carrier.go:47:6 flowSumflow_variadic_first_string__xmod")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:54:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__xmod(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__xmod(s...)
	}
	sinkString(r)
}

func flowSumctrl_2__xmod(xs ...string) string {rt.P("lib/carrier/carrier.go:67:6 flowSumctrl_2__xmod")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:74:6 CtxXmodSC")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__xmod(x, y)
	if rt.D() {
		r = flowSumctrl_2__xmod(s...)
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
