package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_value_call__xwork_keep(n int) int {rt.P("lib/carrier/carrier.go:7:6 flow_value_call__xwork_keep")
	return n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__xwork_keep
	r := f(x)
	sink(r)
}

func flow_value_call_string__xwork_keep(n string) string {rt.P("lib/carrier/carrier.go:20:6 flow_value_call_string__xwork_keep")
	return n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:24:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__xwork_keep
	r := f(x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
