package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowIdent[T any](v T) T {rt.P("lib/carrier/carrier.go:7:6 flowIdent")
	return v
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:27:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:35:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
