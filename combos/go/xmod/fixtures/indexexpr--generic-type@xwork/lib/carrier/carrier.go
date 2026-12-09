package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowBox[T any] struct {
	v T
	w T
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXworkE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:20:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
