package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:22:6 CtxPkgC")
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

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSE")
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

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:52:6 CtxPkgSC")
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
