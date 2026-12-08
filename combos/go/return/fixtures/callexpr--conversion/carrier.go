package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__file(x)
	y := int(r)
	return y
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__file(x)
	y := int(r)
	return y
}
