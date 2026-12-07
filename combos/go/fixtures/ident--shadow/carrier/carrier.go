package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	sink(x)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:16:6 CtxPkgC")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	sink(x)
}

func sink(v int) { rt.Sink(v) }
