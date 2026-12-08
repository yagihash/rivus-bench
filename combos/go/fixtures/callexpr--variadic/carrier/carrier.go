package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSumflow_variadic_first__pkg(xs ...int) int {rt.P("carrier/carrier.go:7:6 flowSumflow_variadic_first__pkg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__pkg(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__pkg(s...)
	}
	sink(r)
}

func flowSumctrl_1__pkg(xs ...int) int {rt.P("carrier/carrier.go:27:6 flowSumctrl_1__pkg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:34:6 CtxPkgC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__pkg(x, y)
	if rt.D() {
		r = flowSumctrl_1__pkg(s...)
	}
	sink(r)
}

func flowSumflow_variadic_first_string__pkg(xs ...string) string {rt.P("carrier/carrier.go:47:6 flowSumflow_variadic_first_string__pkg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:54:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__pkg(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__pkg(s...)
	}
	sinkString(r)
}

func flowSumctrl_2__pkg(xs ...string) string {rt.P("carrier/carrier.go:67:6 flowSumctrl_2__pkg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:74:6 CtxPkgSC")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__pkg(x, y)
	if rt.D() {
		r = flowSumctrl_2__pkg(s...)
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
