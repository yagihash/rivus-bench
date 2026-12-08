package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	return y
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	return y
}
