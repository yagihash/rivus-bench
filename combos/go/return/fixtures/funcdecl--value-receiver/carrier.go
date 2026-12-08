package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	c := flowVal_flow_receiver_copy__file{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:18:6 ctxFileC")
	c := flowVal_ctrl_1__file{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}
