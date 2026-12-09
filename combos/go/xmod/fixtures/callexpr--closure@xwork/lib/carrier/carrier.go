package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	k := ctxSrc
	f := func(n int) int {rt.P("lib/carrier/carrier.go:9:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:19:6 CtxXworkSE")
	k := ctxSrc
	f := func(n string) string {rt.P("lib/carrier/carrier.go:21:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
