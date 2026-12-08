package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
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

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:23:6 CtxPkgI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:39:6 CtxPkgC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:55:6 CtxPkgSE")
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

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:71:6 CtxPkgSC")
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = "c10"
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
