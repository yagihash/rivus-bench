package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_expr_receiver__pkg struct{ base int }

func (a flowAcc_flow_expr_receiver__pkg) add(n int) int {rt.P("carrier/carrier.go:9:42 flowAcc_flow_expr_receiver__pkg.add")
	return a.base + n
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	acc := flowAcc_flow_expr_receiver__pkg{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__pkg.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_ctrl_1__pkg struct{ base int }

func (a flowAcc_ctrl_1__pkg) add(n int) int {rt.P("carrier/carrier.go:25:30 flowAcc_ctrl_1__pkg.add")
	return a.base + n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:29:6 CtxPkgC")
	acc := flowAcc_ctrl_1__pkg{base: 10}
	f := flowAcc_ctrl_1__pkg.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_flow_expr_receiver_string__pkg struct{ base string }

func (a flowAcc_flow_expr_receiver_string__pkg) add(n string) string {rt.P("carrier/carrier.go:41:49 flowAcc_flow_expr_receiver_string__pkg.add")
	return a.base + n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:45:6 CtxPkgSE")
	acc := flowAcc_flow_expr_receiver_string__pkg{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__pkg.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

type flowAcc_ctrl_2__pkg struct{ base string }

func (a flowAcc_ctrl_2__pkg) add(n string) string {rt.P("carrier/carrier.go:57:30 flowAcc_ctrl_2__pkg.add")
	return a.base + n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:61:6 CtxPkgSC")
	acc := flowAcc_ctrl_2__pkg{base: "c10"}
	f := flowAcc_ctrl_2__pkg.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
