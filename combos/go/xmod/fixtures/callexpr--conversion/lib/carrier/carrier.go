package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowTflow_convert__xmod int

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__xmod(x)
	y := int(r)
	sink(y)
}

type flowTctrl_1__xmod int

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:20:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__xmod(x)
	y := int(r)
	sink(y)
}

type flowTflow_convert_string__xmod string

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__xmod(x)
	y := string(r)
	sinkString(y)
}

type flowTctrl_2__xmod string

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:42:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__xmod(x)
	y := string(r)
	sinkString(y)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
