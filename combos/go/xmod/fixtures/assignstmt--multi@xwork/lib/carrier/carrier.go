package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:15:6 CtxXworkSE")
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
