package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXmodC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodSE")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:34:6 CtxXmodSC")
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
