package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAcc_flow_method_deref__xmod struct{ base int }

func (a flowAcc_flow_method_deref__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:9:42 flowAcc_flow_method_deref__xmod.add")
	return a.base + n
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXmodE")
	acc := flowAcc_flow_method_deref__xmod{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_ctrl_1__xmod struct{ base int }

func (a flowAcc_ctrl_1__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:25:31 flowAcc_ctrl_1__xmod.add")
	return a.base + n
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodC")
	acc := flowAcc_ctrl_1__xmod{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref_string__xmod struct{ base string }

func (a flowAcc_flow_method_deref_string__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:41:49 flowAcc_flow_method_deref_string__xmod.add")
	return a.base + n
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:45:6 CtxXmodSE")
	acc := flowAcc_flow_method_deref_string__xmod{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_ctrl_2__xmod struct{ base string }

func (a flowAcc_ctrl_2__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:57:31 flowAcc_ctrl_2__xmod.add")
	return a.base + n
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:61:6 CtxXmodSC")
	acc := flowAcc_ctrl_2__xmod{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
