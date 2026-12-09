package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:23:6 CtxXworkSE")
	c := 40
	u := "c50"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
