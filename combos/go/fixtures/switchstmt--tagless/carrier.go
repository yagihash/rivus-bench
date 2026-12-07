package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:23:6 ctxFileI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:39:6 ctxFileC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}
