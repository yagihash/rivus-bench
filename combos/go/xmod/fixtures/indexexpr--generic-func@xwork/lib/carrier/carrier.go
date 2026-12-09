package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowIdent[T any](v T) T {rt.P("lib/carrier/carrier.go:7:6 flowIdent")
	return v
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:19:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
