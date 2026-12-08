package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_bound_receiver__pkg struct{ base int }

func (a flowAcc_flow_bound_receiver__pkg) add(n int) int {rt.P("carrier/carrier.go:9:43 flowAcc_flow_bound_receiver__pkg.add")
	return a.base + n
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	acc := flowAcc_flow_bound_receiver__pkg{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__pkg struct{ base int }

func (a flowAcc_ctrl_1__pkg) add(n int) int {rt.P("carrier/carrier.go:24:30 flowAcc_ctrl_1__pkg.add")
	return a.base + n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:28:6 CtxPkgC")
	acc := flowAcc_ctrl_1__pkg{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver_string__pkg struct{ base string }

func (a flowAcc_flow_bound_receiver_string__pkg) add(n string) string {rt.P("carrier/carrier.go:39:50 flowAcc_flow_bound_receiver_string__pkg.add")
	return a.base + n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:43:6 CtxPkgSE")
	acc := flowAcc_flow_bound_receiver_string__pkg{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_ctrl_2__pkg struct{ base string }

func (a flowAcc_ctrl_2__pkg) add(n string) string {rt.P("carrier/carrier.go:54:30 flowAcc_ctrl_2__pkg.add")
	return a.base + n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:58:6 CtxPkgSC")
	acc := flowAcc_ctrl_2__pkg{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
