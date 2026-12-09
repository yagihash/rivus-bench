package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:24:6 CtxXworkSE")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
