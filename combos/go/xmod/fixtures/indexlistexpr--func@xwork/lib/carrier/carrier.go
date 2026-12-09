package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowApply[A, B any](a A, f func(A) B) B {rt.P("lib/carrier/carrier.go:7:6 flowApply")
	return f(a)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("lib/carrier/carrier.go:15:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:22:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("lib/carrier/carrier.go:26:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
