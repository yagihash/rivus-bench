package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodC")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodSE")
	ch := make(chan string, 2)
	a := "c10"
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSC")
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
