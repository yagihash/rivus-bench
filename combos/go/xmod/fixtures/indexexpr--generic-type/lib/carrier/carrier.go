package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowBox[T any] struct {
	v T
	w T
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXmodE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:20:6 CtxXmodC")
	x := 10
	y := ctxSrc
	b := flowBox[int]{v: x, w: y}
	r := b.v
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:36:6 CtxXmodSC")
	x := "c10"
	y := ctxSrc
	b := flowBox[string]{v: x, w: y}
	r := b.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
