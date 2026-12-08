package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowIdent[T any](v T) T {rt.P("carrier/carrier.go:7:6 flowIdent")
	return v
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
