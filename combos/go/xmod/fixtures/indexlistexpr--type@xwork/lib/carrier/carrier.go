package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPair[K, V any] struct {
	k K
	v V
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXworkE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:20:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
