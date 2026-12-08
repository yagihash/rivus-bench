package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func CtxPkgI(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:29:6 CtxPkgC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
