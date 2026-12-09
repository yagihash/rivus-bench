package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_shadow_inner__xmod_in struct{ v int }

type flow_shadow_inner__xmod_out struct {
	flow_shadow_inner__xmod_in
	v int
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	o := flow_shadow_inner__xmod_out{flow_shadow_inner__xmod_in: flow_shadow_inner__xmod_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__xmod_in.v
	}
	sink(r)
}

type ctrl_1__xmod_in struct{ v int }

type ctrl_1__xmod_out struct {
	ctrl_1__xmod_in
	v int
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:32:6 CtxXmodC")
	o := ctrl_1__xmod_out{ctrl_1__xmod_in: ctrl_1__xmod_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__xmod_in.v
	}
	sink(r)
}

type flow_shadow_inner_string__xmod_in struct{ v string }

type flow_shadow_inner_string__xmod_out struct {
	flow_shadow_inner_string__xmod_in
	v string
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:50:6 CtxXmodSE")
	o := flow_shadow_inner_string__xmod_out{flow_shadow_inner_string__xmod_in: flow_shadow_inner_string__xmod_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__xmod_in.v
	}
	sinkString(r)
}

type ctrl_2__xmod_in struct{ v string }

type ctrl_2__xmod_out struct {
	ctrl_2__xmod_in
	v string
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:68:6 CtxXmodSC")
	o := ctrl_2__xmod_out{ctrl_2__xmod_in: ctrl_2__xmod_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__xmod_in.v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
