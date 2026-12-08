package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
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
	sink(x)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:21:6 CtxPkgC")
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
	sink(x)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:35:6 CtxPkgSE")
	x := ctxSrc
	{
		x := "c20"
		_ = x
	}
	{
		if rt.D() {
			x = "c30"
		}
	}
	sinkString(x)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:49:6 CtxPkgSC")
	x := "c10"
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = "c30"
		}
	}
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
