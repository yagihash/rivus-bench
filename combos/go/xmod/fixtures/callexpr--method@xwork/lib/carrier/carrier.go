package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAccflow_method_receiver__xwork struct{ base int }

func (a flowAccflow_method_receiver__xwork) add(n int) int {rt.P("lib/carrier/carrier.go:9:45 flowAccflow_method_receiver__xwork.add")
	return a.base + n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	acc := flowAccflow_method_receiver__xwork{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver_string__xwork struct{ base string }

func (a flowAccflow_method_receiver_string__xwork) add(n string) string {rt.P("lib/carrier/carrier.go:24:52 flowAccflow_method_receiver_string__xwork.add")
	return a.base + n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:28:6 CtxXworkSE")
	acc := flowAccflow_method_receiver_string__xwork{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
