package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__file(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__file(s...)
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__file(x, y)
	if rt.D() {
		r = flowSumctrl_1__file(s...)
	}
	return r
}
