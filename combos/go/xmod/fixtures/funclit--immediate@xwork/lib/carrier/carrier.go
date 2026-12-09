package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("lib/carrier/carrier.go:12:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkSE")
	x := ctxSrc
	k := "c20"
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("lib/carrier/carrier.go:23:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
