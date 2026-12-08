package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__file(a)
	r := c()
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__file(a)
	r := c()
	return r
}
