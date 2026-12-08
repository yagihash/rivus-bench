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

type flowTflow_convert_string__pkg string

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:31:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__pkg(x)
	y := string(r)
	sinkString(y)
}

type flowTctrl_2__pkg string

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:42:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__pkg(x)
	y := string(r)
	sinkString(y)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
