package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:14:6 ctxFileC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}
