package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}
