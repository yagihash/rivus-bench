package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
