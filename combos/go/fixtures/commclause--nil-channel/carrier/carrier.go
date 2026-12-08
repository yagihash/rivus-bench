package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:22:6 CtxPkgC")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSE")
	var none chan string
	ch := make(chan string, 1)
	a := ctxSrc
	ch <- a
	r := ""
	select {
	case v := <-none:
		r = v + "c20"
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:52:6 CtxPkgSC")
	var none chan string
	ch := make(chan string, 1)
	a := "c10"
	ch <- a
	r := ""
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
