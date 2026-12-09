package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_method_deref__xwork struct{ base int }

func (a flowAcc_flow_method_deref__xwork) add(n int) int {rt.P("lib/carrier/carrier.go:9:43 flowAcc_flow_method_deref__xwork.add")
	return a.base + n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	acc := flowAcc_flow_method_deref__xwork{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref_string__xwork struct{ base string }

func (a flowAcc_flow_method_deref_string__xwork) add(n string) string {rt.P("lib/carrier/carrier.go:25:50 flowAcc_flow_method_deref_string__xwork.add")
	return a.base + n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXworkSE")
	acc := flowAcc_flow_method_deref_string__xwork{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
