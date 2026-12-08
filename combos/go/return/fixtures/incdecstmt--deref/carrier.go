package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	return x
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	return x
}
