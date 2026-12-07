package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowTflow_convert__pkg int

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__pkg(x)
	y := int(r)
	sink(y)
}

type flowTctrl_1__pkg int

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:20:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__pkg(x)
	y := int(r)
	sink(y)
}

func sink(v int) { rt.Sink(v) }
