package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:27:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSC")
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
