package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:16:6 CtxPkgC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:25:6 CtxPkgSE")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:34:6 CtxPkgSC")
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
