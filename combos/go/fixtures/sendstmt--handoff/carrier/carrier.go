package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("carrier/carrier.go:12:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("carrier/carrier.go:24:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:31:6 CtxPkgSE")
	ch := make(chan string)
	a := ctxSrc
	b := "c20"
	_ = b
	go func() {rt.P("carrier/carrier.go:36:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:43:6 CtxPkgSC")
	ch := make(chan string)
	a := "c10"
	b := ctxSrc
	_ = b
	go func() {rt.P("carrier/carrier.go:48:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
