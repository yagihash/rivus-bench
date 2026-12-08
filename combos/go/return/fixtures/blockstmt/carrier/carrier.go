package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:21:6 CtxPkgC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
