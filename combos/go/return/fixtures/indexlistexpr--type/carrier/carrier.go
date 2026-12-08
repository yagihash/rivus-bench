package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPair[K, V any] struct {
	k K
	v V
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:12:6 CtxPkgE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:20:6 CtxPkgC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
