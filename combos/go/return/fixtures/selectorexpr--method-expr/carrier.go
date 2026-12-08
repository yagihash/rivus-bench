package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	acc := flowAcc_flow_expr_receiver__file{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__file.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:17:6 ctxFileC")
	acc := flowAcc_ctrl_1__file{base: 10}
	f := flowAcc_ctrl_1__file.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	return r
}
