package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_shadow_inner__xwork_in struct{ v int }

type flow_shadow_inner__xwork_out struct {
	flow_shadow_inner__xwork_in
	v int
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXworkE")
	o := flow_shadow_inner__xwork_out{flow_shadow_inner__xwork_in: flow_shadow_inner__xwork_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__xwork_in.v
	}
	sink(r)
}

type flow_shadow_inner_string__xwork_in struct{ v string }

type flow_shadow_inner_string__xwork_out struct {
	flow_shadow_inner_string__xwork_in
	v string
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:32:6 CtxXworkSE")
	o := flow_shadow_inner_string__xwork_out{flow_shadow_inner_string__xwork_in: flow_shadow_inner_string__xwork_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__xwork_in.v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
