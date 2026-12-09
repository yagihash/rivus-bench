package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:20:6 CtxXmodC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:33:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:46:6 CtxXmodSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
