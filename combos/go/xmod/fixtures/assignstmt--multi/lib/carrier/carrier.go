package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodC")
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodSE")
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodSC")
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
