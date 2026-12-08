package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:25:6 CtxPkgC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:43:6 CtxPkgSE")
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:61:6 CtxPkgSC")
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
