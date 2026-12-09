package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	a := [2]int{ctxSrc, 20}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodC")
	a := [2]int{10, ctxSrc}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodSE")
	a := [2]string{ctxSrc, "c20"}
	t := a[:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSC")
	a := [2]string{"c10", ctxSrc}
	t := a[:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
