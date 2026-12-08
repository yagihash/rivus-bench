package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	var (
		a = ctxSrc
		b = 20
	)
	u := 30
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:21:6 ctxFileC")
	var (
		a = 10
		b = 20
	)
	u := ctxSrc
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:35:6 ctxFileSE")
	var (
		a = ctxSrc
		b = "c20"
	)
	u := "c30"
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:49:6 ctxFileSC")
	var (
		a = "c10"
		b = "c20"
	)
	u := ctxSrc
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sinkString(r)
}
