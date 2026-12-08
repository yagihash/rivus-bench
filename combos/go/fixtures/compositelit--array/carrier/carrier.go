package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := [2]int{ctxSrc, 20}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	a := [2]int{10, 20}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:29:6 CtxPkgSE")
	a := [2]string{ctxSrc, "c20"}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:40:6 CtxPkgSC")
	a := [2]string{"c10", "c20"}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
