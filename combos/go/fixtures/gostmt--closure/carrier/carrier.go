package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go func() {rt.P("carrier/carrier.go:12:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go func() {rt.P("carrier/carrier.go:24:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func sink(v int) { rt.Sink(v) }
