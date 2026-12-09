package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:21:6 CtxXmodI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:35:6 CtxXmodC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodSE")
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:63:6 CtxXmodSC")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
