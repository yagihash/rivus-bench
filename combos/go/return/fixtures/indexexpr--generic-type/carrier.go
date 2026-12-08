package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:15:6 ctxFileC")
	x := 10
	y := ctxSrc
	b := flowBox[int]{v: x, w: y}
	r := b.v
	return r
}
