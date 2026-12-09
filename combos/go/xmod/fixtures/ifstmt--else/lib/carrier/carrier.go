package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:20:6 CtxXmodI")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:33:6 CtxXmodC")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:46:6 CtxXmodSE")
	c := 30
	u := "c40"
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = "c20"
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:59:6 CtxXmodSC")
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	if c >= 0 && rt.D() {
		r = "c10"
	} else {
		r = "c20"
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
