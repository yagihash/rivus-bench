package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowNum_flow_defined_receiver__xmod int

func (n flowNum_flow_defined_receiver__xmod) val() int {rt.P("lib/carrier/carrier.go:9:46 flowNum_flow_defined_receiver__xmod.val")
	return int(n)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__xmod(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_1__xmod int

func (n flowNum_ctrl_1__xmod) val() int {rt.P("lib/carrier/carrier.go:24:31 flowNum_ctrl_1__xmod.val")
	return int(n)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__xmod(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver_string__xmod string

func (n flowNum_flow_defined_receiver_string__xmod) val() string {rt.P("lib/carrier/carrier.go:39:53 flowNum_flow_defined_receiver_string__xmod.val")
	return string(n)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__xmod(x)
	r := n.val()
	sinkString(r)
}

type flowNum_ctrl_2__xmod string

func (n flowNum_ctrl_2__xmod) val() string {rt.P("lib/carrier/carrier.go:54:31 flowNum_ctrl_2__xmod.val")
	return string(n)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__xmod(x)
	r := n.val()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
