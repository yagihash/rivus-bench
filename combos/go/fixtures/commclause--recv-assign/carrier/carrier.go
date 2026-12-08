package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:29:6 CtxPkgSE")
	ch := make(chan string, 1)
	a := ctxSrc
	v := "c20"
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:40:6 CtxPkgSC")
	ch := make(chan string, 1)
	a := "c10"
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
