package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 30
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	x := ctxSrc
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		*p = "c20"
	}
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		*p = "c20"
	}
	sinkString(x)
}
