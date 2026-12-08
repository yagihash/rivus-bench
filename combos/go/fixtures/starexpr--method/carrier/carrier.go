package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_method_deref__pkg struct{ base int }

func (a flowAcc_flow_method_deref__pkg) add(n int) int {rt.P("carrier/carrier.go:9:41 flowAcc_flow_method_deref__pkg.add")
	return a.base + n
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	acc := flowAcc_flow_method_deref__pkg{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_ctrl_1__pkg struct{ base int }

func (a flowAcc_ctrl_1__pkg) add(n int) int {rt.P("carrier/carrier.go:25:30 flowAcc_ctrl_1__pkg.add")
	return a.base + n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:29:6 CtxPkgC")
	acc := flowAcc_ctrl_1__pkg{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref_string__pkg struct{ base string }

func (a flowAcc_flow_method_deref_string__pkg) add(n string) string {rt.P("carrier/carrier.go:41:48 flowAcc_flow_method_deref_string__pkg.add")
	return a.base + n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:45:6 CtxPkgSE")
	acc := flowAcc_flow_method_deref_string__pkg{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_ctrl_2__pkg struct{ base string }

func (a flowAcc_ctrl_2__pkg) add(n string) string {rt.P("carrier/carrier.go:57:30 flowAcc_ctrl_2__pkg.add")
	return a.base + n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:61:6 CtxPkgSC")
	acc := flowAcc_ctrl_2__pkg{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
