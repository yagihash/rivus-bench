package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:25:6 ctxFileC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSE")
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:61:6 ctxFileSC")
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}
