package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	_ = y
	x--
	sink(x)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:15:6 ctxFileC")
	x := 10
	y := ctxSrc
	_ = y
	x--
	sink(x)
}
