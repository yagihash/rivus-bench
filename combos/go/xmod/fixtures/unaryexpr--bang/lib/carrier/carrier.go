package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodI")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
