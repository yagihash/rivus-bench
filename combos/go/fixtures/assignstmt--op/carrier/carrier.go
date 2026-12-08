package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	x += y
	sink(x)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:16:6 CtxPkgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	x += y
	sink(x)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:25:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	x += y
	sinkString(x)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:34:6 CtxPkgSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	x += y
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
