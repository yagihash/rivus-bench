package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__file(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__file(x, y, z)
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__file(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__file(x, y, z)
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__file(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__file(x, y, z)
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__file(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__file(x, y, z)
	}
	sinkString(r)
}
