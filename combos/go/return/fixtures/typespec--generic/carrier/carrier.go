package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowBoxT[T any] struct{ v T }

func (b flowBoxT[T]) get() T {rt.P("carrier/carrier.go:9:22 flowBoxT.get")
	return b.v
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:22:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
