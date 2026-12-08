package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	f := flowPickflow_value_first__file
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:17:6 ctxFileC")
	f := flowPickctrl_1__file
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	return r
}
