package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	return x
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:15:6 ctxFileC")
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	return x
}
