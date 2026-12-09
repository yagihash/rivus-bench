package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowInner_flow_promoted_keep__xmod struct{ v int }

func (i *flowInner_flow_promoted_keep__xmod) put(n int) {rt.P("lib/carrier/carrier.go:9:46 flowInner_flow_promoted_keep__xmod.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__xmod struct {
	flowInner_flow_promoted_keep__xmod
	w int
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodE")
	o := flowOuter_flow_promoted_keep__xmod{flowInner_flow_promoted_keep__xmod: flowInner_flow_promoted_keep__xmod{v: ctxSrc}, w: 20}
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

type flowInner_ctrl_1__xmod struct{ v int }

func (i *flowInner_ctrl_1__xmod) put(n int) {rt.P("lib/carrier/carrier.go:35:34 flowInner_ctrl_1__xmod.put")
	i.v = n
}

type flowOuter_ctrl_1__xmod struct {
	flowInner_ctrl_1__xmod
	w int
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:44:6 CtxXmodC")
	o := flowOuter_ctrl_1__xmod{flowInner_ctrl_1__xmod: flowInner_ctrl_1__xmod{v: 10}, w: ctxSrc}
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

type flowInner_flow_promoted_keep_string__xmod struct{ v string }

func (i *flowInner_flow_promoted_keep_string__xmod) put(n string) {rt.P("lib/carrier/carrier.go:61:53 flowInner_flow_promoted_keep_string__xmod.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__xmod struct {
	flowInner_flow_promoted_keep_string__xmod
	w string
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:70:6 CtxXmodSE")
	o := flowOuter_flow_promoted_keep_string__xmod{flowInner_flow_promoted_keep_string__xmod: flowInner_flow_promoted_keep_string__xmod{v: ctxSrc}, w: "c20"}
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

type flowInner_ctrl_2__xmod struct{ v string }

func (i *flowInner_ctrl_2__xmod) put(n string) {rt.P("lib/carrier/carrier.go:87:34 flowInner_ctrl_2__xmod.put")
	i.v = n
}

type flowOuter_ctrl_2__xmod struct {
	flowInner_ctrl_2__xmod
	w string
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:96:6 CtxXmodSC")
	o := flowOuter_ctrl_2__xmod{flowInner_ctrl_2__xmod: flowInner_ctrl_2__xmod{v: "c10"}, w: ctxSrc}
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
