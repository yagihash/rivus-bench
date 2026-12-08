package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	return x
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgC")
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	return x
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
