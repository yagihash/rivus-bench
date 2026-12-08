package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:23:6 CtxPkgC")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:39:6 CtxPkgSE")
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:55:6 CtxPkgSC")
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
