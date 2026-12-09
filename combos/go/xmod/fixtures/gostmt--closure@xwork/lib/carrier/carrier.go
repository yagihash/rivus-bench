package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go func() {rt.P("lib/carrier/carrier.go:12:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:19:6 CtxXworkSE")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go func() {rt.P("lib/carrier/carrier.go:24:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
