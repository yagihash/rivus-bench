package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowNum_flow_defined_receiver__pkg int

func (n flowNum_flow_defined_receiver__pkg) val() int {rt.P("carrier/carrier.go:9:45 flowNum_flow_defined_receiver__pkg.val")
	return int(n)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__pkg(x)
	r := n.val()
	return r
}

type flowNum_ctrl_1__pkg int

func (n flowNum_ctrl_1__pkg) val() int {rt.P("carrier/carrier.go:24:30 flowNum_ctrl_1__pkg.val")
	return int(n)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:28:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__pkg(x)
	r := n.val()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
