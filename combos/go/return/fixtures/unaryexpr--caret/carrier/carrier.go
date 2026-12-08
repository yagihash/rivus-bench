package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
