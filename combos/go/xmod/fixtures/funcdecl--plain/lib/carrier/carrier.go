package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPick_flow_param_result__xmod(a, b int, rest ...int) (r int) {rt.P("lib/carrier/carrier.go:7:6 flowPick_flow_param_result__xmod")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXmodE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__xmod(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__xmod(x, y, z)
	}
	sink(r)
}

func flowPick_ctrl_1__xmod(a, b int, rest ...int) (r int) {rt.P("lib/carrier/carrier.go:27:6 flowPick_ctrl_1__xmod")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:36:6 CtxXmodC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__xmod(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__xmod(x, y, z)
	}
	sink(r)
}

func flowPick_flow_param_result_string__xmod(a, b string, rest ...string) (r string) {rt.P("lib/carrier/carrier.go:47:6 flowPick_flow_param_result_string__xmod")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:56:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__xmod(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__xmod(x, y, z)
	}
	sinkString(r)
}

func flowPick_ctrl_2__xmod(a, b string, rest ...string) (r string) {rt.P("lib/carrier/carrier.go:67:6 flowPick_ctrl_2__xmod")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:76:6 CtxXmodSC")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__xmod(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__xmod(x, y, z)
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
