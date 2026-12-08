package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
