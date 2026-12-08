package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
