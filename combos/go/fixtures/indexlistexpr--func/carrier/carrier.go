package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowApply[A, B any](a A, f func(A) B) B {rt.P("carrier/carrier.go:7:6 flowApply")
	return f(a)
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("carrier/carrier.go:15:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:22:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("carrier/carrier.go:26:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func sink(v int) { rt.Sink(v) }
