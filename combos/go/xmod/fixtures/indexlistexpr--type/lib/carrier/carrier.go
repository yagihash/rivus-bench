package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPair[K, V any] struct {
	k K
	v V
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXmodE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:20:6 CtxXmodC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:36:6 CtxXmodSC")
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
