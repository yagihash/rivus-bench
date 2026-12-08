package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	var (
		a = ctxSrc
		b = 20
	)
	u := 30
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:21:6 CtxPkgC")
	var (
		a = 10
		b = 20
	)
	u := ctxSrc
	_ = u
	r := a
	if rt.D() {
		r = b
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
