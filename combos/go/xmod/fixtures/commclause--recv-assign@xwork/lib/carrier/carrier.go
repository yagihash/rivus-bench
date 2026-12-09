package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkSE")
	ch := make(chan string, 1)
	a := ctxSrc
	v := "c20"
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
