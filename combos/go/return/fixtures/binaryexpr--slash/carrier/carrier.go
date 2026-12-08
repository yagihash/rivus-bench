package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:16:6 CtxPkgC")
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
