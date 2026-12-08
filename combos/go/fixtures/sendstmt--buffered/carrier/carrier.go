package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:27:6 CtxPkgSE")
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	ch <- a
	ch <- b
	r := <-ch
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSC")
	ch := make(chan string, 2)
	a := "c10"
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
