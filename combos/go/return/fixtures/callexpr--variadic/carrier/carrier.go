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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__pkg(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__pkg(s...)
	}
	return r
}

func flowSumctrl_1__pkg(xs ...int) int {rt.P("carrier/carrier.go:27:6 flowSumctrl_1__pkg")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:34:6 CtxPkgC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__pkg(x, y)
	if rt.D() {
		r = flowSumctrl_1__pkg(s...)
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
