package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_bound_receiver__xmod struct{ base int }

func (a flowAcc_flow_bound_receiver__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:9:44 flowAcc_flow_bound_receiver__xmod.add")
	return a.base + n
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXmodE")
	acc := flowAcc_flow_bound_receiver__xmod{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__xmod struct{ base int }

func (a flowAcc_ctrl_1__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:24:31 flowAcc_ctrl_1__xmod.add")
	return a.base + n
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodC")
	acc := flowAcc_ctrl_1__xmod{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver_string__xmod struct{ base string }

func (a flowAcc_flow_bound_receiver_string__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:39:51 flowAcc_flow_bound_receiver_string__xmod.add")
	return a.base + n
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSE")
	acc := flowAcc_flow_bound_receiver_string__xmod{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_ctrl_2__xmod struct{ base string }

func (a flowAcc_ctrl_2__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:54:31 flowAcc_ctrl_2__xmod.add")
	return a.base + n
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodSC")
	acc := flowAcc_ctrl_2__xmod{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
