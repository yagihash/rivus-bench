package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:14:6 CtxPkgC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:21:6 CtxPkgSE")
	a := [2]string{ctxSrc, "mark"}
	b := a
	a[0] = "c20"
	sinkString(b[0])
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:28:6 CtxPkgSC")
	a := [2]string{"c10", "mark"}
	b := a
	a[0] = ctxSrc
	sinkString(b[0])
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
