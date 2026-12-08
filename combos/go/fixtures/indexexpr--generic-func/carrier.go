package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:15:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:23:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}
