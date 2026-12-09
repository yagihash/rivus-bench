package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	sink(x)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXmodC")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	sink(x)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodSE")
	x := ctxSrc
	if rt.D() {
		x := "c20"
		_ = x
	}
	sinkString(x)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:34:6 CtxXmodSC")
	x := "c10"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
