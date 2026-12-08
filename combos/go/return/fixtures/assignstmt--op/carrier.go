package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	x += y
	return x
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	x += y
	return x
}
