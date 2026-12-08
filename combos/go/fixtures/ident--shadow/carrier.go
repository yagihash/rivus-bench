package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	x := ctxSrc
	if rt.D() {
		x := "c20"
		_ = x
	}
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	x := "c10"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	sinkString(x)
}
