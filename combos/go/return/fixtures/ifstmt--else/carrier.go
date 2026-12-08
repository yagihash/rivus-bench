package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	return r
}

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileI")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:33:6 ctxFileC")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}
