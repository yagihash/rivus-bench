package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowNum_flow_defined_receiver__xwork int

func (n flowNum_flow_defined_receiver__xwork) val() int {rt.P("lib/carrier/carrier.go:9:47 flowNum_flow_defined_receiver__xwork.val")
	return int(n)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__xwork(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver_string__xwork string

func (n flowNum_flow_defined_receiver_string__xwork) val() string {rt.P("lib/carrier/carrier.go:24:54 flowNum_flow_defined_receiver_string__xwork.val")
	return string(n)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:28:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__xwork(x)
	r := n.val()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
