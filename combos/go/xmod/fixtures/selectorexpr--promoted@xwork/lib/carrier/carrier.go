package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowInner_flow_promoted_keep__xwork struct{ v int }

func (i *flowInner_flow_promoted_keep__xwork) put(n int) {rt.P("lib/carrier/carrier.go:9:47 flowInner_flow_promoted_keep__xwork.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__xwork struct {
	flowInner_flow_promoted_keep__xwork
	w int
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkE")
	o := flowOuter_flow_promoted_keep__xwork{flowInner_flow_promoted_keep__xwork: flowInner_flow_promoted_keep__xwork{v: ctxSrc}, w: 20}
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

type flowInner_flow_promoted_keep_string__xwork struct{ v string }

func (i *flowInner_flow_promoted_keep_string__xwork) put(n string) {rt.P("lib/carrier/carrier.go:35:54 flowInner_flow_promoted_keep_string__xwork.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__xwork struct {
	flowInner_flow_promoted_keep_string__xwork
	w string
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:44:6 CtxXworkSE")
	o := flowOuter_flow_promoted_keep_string__xwork{flowInner_flow_promoted_keep_string__xwork: flowInner_flow_promoted_keep_string__xwork{v: ctxSrc}, w: "c20"}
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
