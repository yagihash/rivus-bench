package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:29:6 CtxPkgC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:40:6 CtxPkgSE")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:51:6 CtxPkgSC")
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
