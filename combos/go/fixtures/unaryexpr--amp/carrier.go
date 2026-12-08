package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:15:6 ctxFileC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:23:6 ctxFileSE")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSC")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
}
