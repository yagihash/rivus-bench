package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:20:6 ctxFileI")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:33:6 ctxFileC")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:46:6 ctxFileSE")
	c := 30
	u := "c40"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = "c20"
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:59:6 ctxFileSC")
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}
