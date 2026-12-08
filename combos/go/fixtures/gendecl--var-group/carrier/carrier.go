package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	var (
		a = ctxSrc
		b = 20
	)
	u := 30
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:21:6 CtxPkgC")
	var (
		a = 10
		b = 20
	)
	u := ctxSrc
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:35:6 CtxPkgSE")
	var (
		a = ctxSrc
		b = "c20"
	)
	u := "c30"
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:49:6 CtxPkgSC")
	var (
		a = "c10"
		b = "c20"
	)
	u := ctxSrc
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
