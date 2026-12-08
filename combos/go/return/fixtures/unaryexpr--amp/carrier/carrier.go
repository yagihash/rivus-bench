package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
