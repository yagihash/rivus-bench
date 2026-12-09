package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:17:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
