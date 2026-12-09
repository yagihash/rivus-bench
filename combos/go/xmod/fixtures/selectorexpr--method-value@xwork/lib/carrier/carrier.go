package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_bound_receiver__xwork struct{ base int }

func (a flowAcc_flow_bound_receiver__xwork) add(n int) int {rt.P("lib/carrier/carrier.go:9:45 flowAcc_flow_bound_receiver__xwork.add")
	return a.base + n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	acc := flowAcc_flow_bound_receiver__xwork{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver_string__xwork struct{ base string }

func (a flowAcc_flow_bound_receiver_string__xwork) add(n string) string {rt.P("lib/carrier/carrier.go:24:52 flowAcc_flow_bound_receiver_string__xwork.add")
	return a.base + n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:28:6 CtxXworkSE")
	acc := flowAcc_flow_bound_receiver_string__xwork{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
