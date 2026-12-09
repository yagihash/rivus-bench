package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_expr_receiver__xwork struct{ base int }

func (a flowAcc_flow_expr_receiver__xwork) add(n int) int {rt.P("lib/carrier/carrier.go:9:44 flowAcc_flow_expr_receiver__xwork.add")
	return a.base + n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	acc := flowAcc_flow_expr_receiver__xwork{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__xwork.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_flow_expr_receiver_string__xwork struct{ base string }

func (a flowAcc_flow_expr_receiver_string__xwork) add(n string) string {rt.P("lib/carrier/carrier.go:25:51 flowAcc_flow_expr_receiver_string__xwork.add")
	return a.base + n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXworkSE")
	acc := flowAcc_flow_expr_receiver_string__xwork{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__xwork.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
