package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	return y
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:16:6 CtxPkgC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	return y
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
