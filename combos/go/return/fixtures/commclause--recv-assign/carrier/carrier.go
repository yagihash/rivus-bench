package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
