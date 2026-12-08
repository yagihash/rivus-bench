package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:15:6 CtxPkgC")
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:23:6 CtxPkgSE")
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:31:6 CtxPkgSC")
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
