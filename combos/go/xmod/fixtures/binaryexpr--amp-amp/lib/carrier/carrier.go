package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSE")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:51:6 CtxXmodSC")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
