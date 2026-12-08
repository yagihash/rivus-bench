package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPair[K, V any] struct {
	k K
	v V
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:12:6 CtxPkgE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:20:6 CtxPkgC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:28:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:36:6 CtxPkgSC")
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
