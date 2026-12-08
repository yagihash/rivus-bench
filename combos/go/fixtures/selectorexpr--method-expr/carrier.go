package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	acc := flowAcc_flow_expr_receiver__file{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__file.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:17:6 ctxFileC")
	acc := flowAcc_ctrl_1__file{base: 10}
	f := flowAcc_ctrl_1__file.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:27:6 ctxFileSE")
	acc := flowAcc_flow_expr_receiver_string__file{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__file.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSC")
	acc := flowAcc_ctrl_2__file{base: "c10"}
	f := flowAcc_ctrl_2__file.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sinkString(r)
}
