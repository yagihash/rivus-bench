package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	x := 20
	set := func(n int) {rt.P("lib/carrier/carrier.go:9:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:19:6 CtxXworkSE")
	x := "c20"
	set := func(n string) {rt.P("lib/carrier/carrier.go:21:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
