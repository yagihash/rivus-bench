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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:16:6 CtxPkgE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__pkg(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__pkg(x, y, z)
	}
	return r
}

func flowPick_ctrl_1__pkg(a, b int, rest ...int) (r int) {rt.P("carrier/carrier.go:27:6 flowPick_ctrl_1__pkg")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__pkg(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__pkg(x, y, z)
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
