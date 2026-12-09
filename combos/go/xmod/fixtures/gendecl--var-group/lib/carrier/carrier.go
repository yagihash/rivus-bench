package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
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

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:21:6 CtxXmodC")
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

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:35:6 CtxXmodSE")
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

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodSC")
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
