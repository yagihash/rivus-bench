package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPick_flow_param_result__xwork(a, b int, rest ...int) (r int) {rt.P("lib/carrier/carrier.go:7:6 flowPick_flow_param_result__xwork")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXworkE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__xwork(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__xwork(x, y, z)
	}
	sink(r)
}

func flowPick_flow_param_result_string__xwork(a, b string, rest ...string) (r string) {rt.P("lib/carrier/carrier.go:27:6 flowPick_flow_param_result_string__xwork")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:36:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__xwork(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__xwork(x, y, z)
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
