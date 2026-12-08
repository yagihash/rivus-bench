package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}
