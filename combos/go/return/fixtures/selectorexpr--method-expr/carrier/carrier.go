package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_expr_receiver__pkg struct{ base int }

func (a flowAcc_flow_expr_receiver__pkg) add(n int) int {rt.P("carrier/carrier.go:9:42 flowAcc_flow_expr_receiver__pkg.add")
	return a.base + n
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	acc := flowAcc_flow_expr_receiver__pkg{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__pkg.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	return r
}

type flowAcc_ctrl_1__pkg struct{ base int }

func (a flowAcc_ctrl_1__pkg) add(n int) int {rt.P("carrier/carrier.go:25:30 flowAcc_ctrl_1__pkg.add")
	return a.base + n
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:29:6 CtxPkgC")
	acc := flowAcc_ctrl_1__pkg{base: 10}
	f := flowAcc_ctrl_1__pkg.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
