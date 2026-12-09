package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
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

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:22:6 CtxXworkSE")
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

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
