package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:16:6 CtxXworkSE")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
