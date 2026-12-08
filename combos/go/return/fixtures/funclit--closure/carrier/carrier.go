package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := 10
	f := func() int {rt.P("carrier/carrier.go:9:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	x := ctxSrc
	f := func() int {rt.P("carrier/carrier.go:21:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
