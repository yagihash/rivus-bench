package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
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

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodC")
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

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:39:6 CtxXmodSE")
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

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:55:6 CtxXmodSC")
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
