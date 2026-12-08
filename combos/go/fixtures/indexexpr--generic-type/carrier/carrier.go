package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowBox[T any] struct {
	v T
	w T
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:12:6 CtxPkgE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:20:6 CtxPkgC")
	x := 10
	y := ctxSrc
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:28:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:36:6 CtxPkgSC")
	x := "c10"
	y := ctxSrc
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
