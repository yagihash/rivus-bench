package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkSE")
	ch := make(chan string, 2)
	a := "c10"
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
