package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	u := 30
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		*p = 20
	}
	sink(x)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodSE")
	x := ctxSrc
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		*p = "c20"
	}
	sinkString(x)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSC")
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
