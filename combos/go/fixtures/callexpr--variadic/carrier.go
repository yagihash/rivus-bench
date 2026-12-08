package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__file(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__file(s...)
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__file(x, y)
	if rt.D() {
		r = flowSumctrl_1__file(s...)
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:33:6 ctxFileSE")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__file(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__file(s...)
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:46:6 ctxFileSC")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__file(x, y)
	if rt.D() {
		r = flowSumctrl_2__file(s...)
	}
	sinkString(r)
}
