package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 30
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	return x
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	return x
}
