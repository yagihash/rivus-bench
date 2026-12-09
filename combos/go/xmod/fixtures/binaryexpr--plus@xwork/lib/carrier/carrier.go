package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := x + y
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:16:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := x + y
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
