package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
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

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodC")
	x := ctxSrc
	f := func() int {rt.P("lib/carrier/carrier.go:21:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodSE")
	x := "c10"
	f := func() string {rt.P("lib/carrier/carrier.go:33:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSC")
	x := ctxSrc
	f := func() string {rt.P("lib/carrier/carrier.go:45:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
