package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:14:6 ctxFileC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:21:6 ctxFileSE")
	a := [2]string{ctxSrc, "mark"}
	b := a
	a[0] = "c20"
	sinkString(b[0])
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:28:6 ctxFileSC")
	a := [2]string{"c10", "mark"}
	b := a
	a[0] = ctxSrc
	sinkString(b[0])
}
