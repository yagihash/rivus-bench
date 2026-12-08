package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:15:6 CtxPkgC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:23:6 CtxPkgSE")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:31:6 CtxPkgSC")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
