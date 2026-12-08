package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	acc := flowAcc_flow_method_deref__file{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:17:6 ctxFileC")
	acc := flowAcc_ctrl_1__file{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return r
}
