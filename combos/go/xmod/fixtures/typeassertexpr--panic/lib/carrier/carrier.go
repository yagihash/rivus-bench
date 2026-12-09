package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXmodC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:27:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSC")
	x := "c10"
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
