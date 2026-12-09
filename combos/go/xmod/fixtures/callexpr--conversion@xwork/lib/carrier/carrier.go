package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowTflow_convert__xwork int

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__xwork(x)
	y := int(r)
	sink(y)
}

type flowTflow_convert_string__xwork string

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:20:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__xwork(x)
	y := string(r)
	sinkString(y)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
