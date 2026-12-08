package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:15:6 ctxFileC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}
