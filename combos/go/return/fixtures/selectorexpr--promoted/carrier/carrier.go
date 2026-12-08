package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowInner_flow_promoted_keep__pkg struct{ v int }

func (i *flowInner_flow_promoted_keep__pkg) put(n int) {rt.P("carrier/carrier.go:9:45 flowInner_flow_promoted_keep__pkg.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__pkg struct {
	flowInner_flow_promoted_keep__pkg
	w int
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgE")
	o := flowOuter_flow_promoted_keep__pkg{flowInner_flow_promoted_keep__pkg: flowInner_flow_promoted_keep__pkg{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

type flowInner_ctrl_1__pkg struct{ v int }

func (i *flowInner_ctrl_1__pkg) put(n int) {rt.P("carrier/carrier.go:35:33 flowInner_ctrl_1__pkg.put")
	i.v = n
}

type flowOuter_ctrl_1__pkg struct {
	flowInner_ctrl_1__pkg
	w int
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:44:6 CtxPkgC")
	o := flowOuter_ctrl_1__pkg{flowInner_ctrl_1__pkg: flowInner_ctrl_1__pkg{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
