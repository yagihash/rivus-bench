package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	x += y
	sink(x)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:16:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	x += y
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
