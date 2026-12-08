package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	return r
}

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:24:6 ctxFileI")
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:41:6 ctxFileC")
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	return r
}
