package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	x := 10
	f := func() int {rt.P("lib/carrier/carrier.go:9:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:19:6 CtxXworkSE")
	x := "c10"
	f := func() string {rt.P("lib/carrier/carrier.go:21:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
