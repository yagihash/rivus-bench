package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	k := ctxSrc
	f := func() int {rt.P("lib/carrier/carrier.go:9:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:21:6 CtxXworkSE")
	k := ctxSrc
	f := func() string {rt.P("lib/carrier/carrier.go:23:7 func-lit")
		return k
	}
	u := "c20"
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
