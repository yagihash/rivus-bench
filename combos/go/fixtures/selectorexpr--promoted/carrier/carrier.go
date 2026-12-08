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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgE")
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
	sink(r)
}

type flowInner_ctrl_1__pkg struct{ v int }

func (i *flowInner_ctrl_1__pkg) put(n int) {rt.P("carrier/carrier.go:35:33 flowInner_ctrl_1__pkg.put")
	i.v = n
}

type flowOuter_ctrl_1__pkg struct {
	flowInner_ctrl_1__pkg
	w int
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:44:6 CtxPkgC")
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
	sink(r)
}

type flowInner_flow_promoted_keep_string__pkg struct{ v string }

func (i *flowInner_flow_promoted_keep_string__pkg) put(n string) {rt.P("carrier/carrier.go:61:52 flowInner_flow_promoted_keep_string__pkg.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__pkg struct {
	flowInner_flow_promoted_keep_string__pkg
	w string
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:70:6 CtxPkgSE")
	o := flowOuter_flow_promoted_keep_string__pkg{flowInner_flow_promoted_keep_string__pkg: flowInner_flow_promoted_keep_string__pkg{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_ctrl_2__pkg struct{ v string }

func (i *flowInner_ctrl_2__pkg) put(n string) {rt.P("carrier/carrier.go:87:33 flowInner_ctrl_2__pkg.put")
	i.v = n
}

type flowOuter_ctrl_2__pkg struct {
	flowInner_ctrl_2__pkg
	w string
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:96:6 CtxPkgSC")
	o := flowOuter_ctrl_2__pkg{flowInner_ctrl_2__pkg: flowInner_ctrl_2__pkg{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
