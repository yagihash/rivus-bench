package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:14:6 CtxXworkSE")
	a := [2]string{ctxSrc, "mark"}
	b := a
	a[0] = "c20"
	sinkString(b[0])
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
