package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("carrier/carrier.go:12:7 func-lit")
		return n + k
	}(x)
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("carrier/carrier.go:23:7 func-lit")
		return n + k
	}(x)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
