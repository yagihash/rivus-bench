package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	a := [2]int{ctxSrc, 20}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkSE")
	a := [2]string{ctxSrc, "c20"}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
