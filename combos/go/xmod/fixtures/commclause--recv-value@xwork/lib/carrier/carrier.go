package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	}
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:21:6 CtxXworkSE")
	ch := make(chan string, 1)
	a := ctxSrc
	u := "c20"
	_ = u
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
