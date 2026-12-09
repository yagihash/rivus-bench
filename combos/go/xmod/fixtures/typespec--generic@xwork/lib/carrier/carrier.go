package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowBoxT[T any] struct{ v T }

func (b flowBoxT[T]) get() T {rt.P("lib/carrier/carrier.go:9:22 flowBoxT.get")
	return b.v
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:22:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
