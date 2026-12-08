package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func ctxFileI(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileI")
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:31:6 ctxFileC")
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSE")
	u := "c40"
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = "c20"
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:55:6 ctxFileSC")
	u := ctxSrc
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}
