package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__file(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__file(x, y, z)
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__file(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__file(x, y, z)
	}
	return r
}
