package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:24:6 CtxPkgI")
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:41:6 CtxPkgC")
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:58:6 CtxPkgSE")
	a := ctxSrc
	b := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:75:6 CtxPkgSC")
	a := "c10"
	b := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = a
		fallthrough
	case false:
		r += b
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
