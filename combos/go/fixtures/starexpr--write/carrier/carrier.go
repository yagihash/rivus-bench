package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	u := 30
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:29:6 CtxPkgSE")
	x := ctxSrc
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		*p = "c20"
	}
	sinkString(x)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:40:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		*p = "c20"
	}
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
