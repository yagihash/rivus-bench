package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	k := ctxSrc
	f := func() int {rt.P("carrier/carrier.go:9:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:21:6 CtxPkgC")
	k := 10
	f := func() int {rt.P("carrier/carrier.go:23:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
