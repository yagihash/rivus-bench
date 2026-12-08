package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:15:6 ctxFileC")
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:23:6 ctxFileSE")
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSC")
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}
