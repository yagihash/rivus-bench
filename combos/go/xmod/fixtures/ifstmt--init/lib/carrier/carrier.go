package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodI")
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodC")
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSE")
	u := "c40"
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = "c20"
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:55:6 CtxXmodSC")
	u := ctxSrc
	_ = u
	r := ""
	if v := 30; v >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
