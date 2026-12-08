package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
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
	sink(r)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:22:6 ctxFileI")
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
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:37:6 ctxFileC")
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
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:52:6 ctxFileSE")
	c := 40
	u := "c50"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = "c20"
	} else {
		r = "c30"
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:67:6 ctxFileSC")
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else if rt.D() {
		r = "c20"
	} else {
		r = "c30"
	}
	sinkString(r)
}
