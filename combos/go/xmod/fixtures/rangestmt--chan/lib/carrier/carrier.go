package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:21:6 CtxXmodC")
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:35:6 CtxXmodSE")
	ch := make(chan string, 1)
	a := ctxSrc
	u := "c20"
	_ = u
	ch <- a
	close(ch)
	r := ""
	for v := range ch {
		r = v
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodSC")
	ch := make(chan string, 1)
	a := "c10"
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := ""
	for v := range ch {
		r = v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
