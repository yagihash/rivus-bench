package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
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

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodC")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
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

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:41:6 CtxXmodSE")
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

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodSC")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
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
