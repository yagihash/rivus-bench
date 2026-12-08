package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("carrier/carrier.go:12:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("carrier/carrier.go:24:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
