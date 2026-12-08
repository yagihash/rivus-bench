package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:21:6 CtxPkgI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:35:6 CtxPkgC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:49:6 CtxPkgSE")
	a := ctxSrc
	c := 30
	u := "c40"
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:63:6 CtxPkgSC")
	a := "c10"
	c := 30
	u := ctxSrc
	_ = u
	r := "c20"
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
