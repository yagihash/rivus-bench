package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodSE")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodSC")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
