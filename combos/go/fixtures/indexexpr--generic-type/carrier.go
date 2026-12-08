package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:15:6 ctxFileC")
	x := 10
	y := ctxSrc
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:23:6 ctxFileSE")
	x := ctxSrc
	y := "c20"
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSC")
	x := "c10"
	y := ctxSrc
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}
