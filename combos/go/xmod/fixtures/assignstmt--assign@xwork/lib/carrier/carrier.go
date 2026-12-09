package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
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

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:23:6 CtxXworkSE")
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

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
