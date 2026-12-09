package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("lib/carrier/carrier.go:12:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("lib/carrier/carrier.go:23:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodSE")
	x := ctxSrc
	k := "c20"
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("lib/carrier/carrier.go:34:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSC")
	x := "c10"
	k := "c20"
	u := ctxSrc
	_ = u
	r := func(n string) string {rt.P("lib/carrier/carrier.go:45:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
