package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXmodC")
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
