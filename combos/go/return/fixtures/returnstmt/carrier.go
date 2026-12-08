package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__file(x, y)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__file(x, y)
	return r
}
