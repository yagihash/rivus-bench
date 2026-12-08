package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func CtxPkgI(ctxSrc int) {rt.P("carrier/carrier.go:22:6 CtxPkgI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:37:6 CtxPkgC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:52:6 CtxPkgSE")
	a := ctxSrc
	c := 30
	u := "c40"
	_ = u
	out := "c20"
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:67:6 CtxPkgSC")
	a := "c10"
	c := 30
	u := ctxSrc
	_ = u
	out := "c20"
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sinkString(out)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
