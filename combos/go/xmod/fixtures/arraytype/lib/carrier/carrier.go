package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:21:6 CtxXmodSE")
	a := [2]string{ctxSrc, "mark"}
	b := a
	a[0] = "c20"
	sinkString(b[0])
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodSC")
	a := [2]string{"c10", "mark"}
	b := a
	a[0] = ctxSrc
	sinkString(b[0])
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
