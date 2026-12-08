package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := [2]int{ctxSrc, 20}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	a := [2]int{10, ctxSrc}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:29:6 CtxPkgSE")
	a := [2]string{ctxSrc, "c20"}
	t := a[:]
	c := "c30"
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:40:6 CtxPkgSC")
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
