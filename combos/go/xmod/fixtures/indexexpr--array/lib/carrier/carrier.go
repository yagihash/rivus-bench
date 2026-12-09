package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodC")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSE")
	var a [2]string
	a[0] = ctxSrc
	a[1] = "c20"
	c := "c30"
	u := "c40"
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:61:6 CtxXmodSC")
	var a [2]string
	a[0] = "c10"
	a[1] = "c20"
	c := "c30"
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
