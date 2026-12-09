package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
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

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodC")
	k := 10
	f := func(n int) int {rt.P("lib/carrier/carrier.go:21:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodSE")
	k := ctxSrc
	f := func(n string) string {rt.P("lib/carrier/carrier.go:33:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSC")
	k := "c10"
	f := func(n string) string {rt.P("lib/carrier/carrier.go:45:7 func-lit")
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
