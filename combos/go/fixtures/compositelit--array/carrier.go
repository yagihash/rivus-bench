package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := [2]int{ctxSrc, 20}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	a := [2]int{10, 20}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	a := [2]string{ctxSrc, "c20"}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	a := [2]string{"c10", "c20"}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}
