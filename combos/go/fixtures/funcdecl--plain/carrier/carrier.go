package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPick_flow_param_result__pkg(a, b int, rest ...int) (r int) {rt.P("carrier/carrier.go:7:6 flowPick_flow_param_result__pkg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:16:6 CtxPkgE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__pkg(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__pkg(x, y, z)
	}
	sink(r)
}

func flowPick_ctrl_1__pkg(a, b int, rest ...int) (r int) {rt.P("carrier/carrier.go:27:6 flowPick_ctrl_1__pkg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__pkg(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__pkg(x, y, z)
	}
	sink(r)
}

func flowPick_flow_param_result_string__pkg(a, b string, rest ...string) (r string) {rt.P("carrier/carrier.go:47:6 flowPick_flow_param_result_string__pkg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:56:6 CtxPkgSE")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__pkg(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__pkg(x, y, z)
	}
	sinkString(r)
}

func flowPick_ctrl_2__pkg(a, b string, rest ...string) (r string) {rt.P("carrier/carrier.go:67:6 flowPick_ctrl_2__pkg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:76:6 CtxPkgSC")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__pkg(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__pkg(x, y, z)
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
