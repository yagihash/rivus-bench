package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("lib/carrier/carrier.go:12:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("lib/carrier/carrier.go:24:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodSE")
	ch := make(chan string)
	a := ctxSrc
	b := "c20"
	_ = b
	go func() {rt.P("lib/carrier/carrier.go:36:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSC")
	ch := make(chan string)
	a := "c10"
	b := ctxSrc
	_ = b
	go func() {rt.P("lib/carrier/carrier.go:48:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
