package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:22:6 ctxFileI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:37:6 ctxFileC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}
