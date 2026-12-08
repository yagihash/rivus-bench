package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	k := ctxSrc
	f := func(n int) int {rt.P("carrier/carrier.go:9:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:19:6 CtxPkgC")
	k := 10
	f := func(n int) int {rt.P("carrier/carrier.go:21:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:31:6 CtxPkgSE")
	k := ctxSrc
	f := func(n string) string {rt.P("carrier/carrier.go:33:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:43:6 CtxPkgSC")
	k := "c10"
	f := func(n string) string {rt.P("carrier/carrier.go:45:7 func-lit")
		return n + k
	}
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
