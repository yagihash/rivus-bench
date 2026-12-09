package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sink(r)
}

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodI")
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:41:6 CtxXmodC")
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodSE")
	a := ctxSrc
	b := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:75:6 CtxXmodSC")
	a := "c10"
	b := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	for i := 0; i < 2; i++ {
		r = a
		if c >= 0 && rt.D() {
			break
		}
		r = b
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
