package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	y := 20
	_ = y
	x--
	sink(x)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodC")
	x := 10
	y := ctxSrc
	_ = y
	x--
	sink(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
