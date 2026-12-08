package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowNum_flow_defined_receiver__pkg int

func (n flowNum_flow_defined_receiver__pkg) val() int {rt.P("carrier/carrier.go:9:45 flowNum_flow_defined_receiver__pkg.val")
	return int(n)
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__pkg(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_1__pkg int

func (n flowNum_ctrl_1__pkg) val() int {rt.P("carrier/carrier.go:24:30 flowNum_ctrl_1__pkg.val")
	return int(n)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:28:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__pkg(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver_string__pkg string

func (n flowNum_flow_defined_receiver_string__pkg) val() string {rt.P("carrier/carrier.go:39:52 flowNum_flow_defined_receiver_string__pkg.val")
	return string(n)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:43:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__pkg(x)
	r := n.val()
	sinkString(r)
}

type flowNum_ctrl_2__pkg string

func (n flowNum_ctrl_2__pkg) val() string {rt.P("carrier/carrier.go:54:30 flowNum_ctrl_2__pkg.val")
	return string(n)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:58:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__pkg(x)
	r := n.val()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
