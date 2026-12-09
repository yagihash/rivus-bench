package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:22:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(string)
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:52:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(string)
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
