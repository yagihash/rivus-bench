package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:23:6 ctxFileC")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:39:6 ctxFileSE")
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:55:6 ctxFileSC")
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}
