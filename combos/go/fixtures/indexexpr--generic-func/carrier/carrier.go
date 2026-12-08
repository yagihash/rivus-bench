package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowIdent[T any](v T) T {rt.P("carrier/carrier.go:7:6 flowIdent")
	return v
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:27:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:35:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
