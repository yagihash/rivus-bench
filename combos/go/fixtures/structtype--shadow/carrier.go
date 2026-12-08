package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	o := flow_shadow_inner__file_out{flow_shadow_inner__file_in: flow_shadow_inner__file_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__file_in.v
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	o := ctrl_1__file_out{ctrl_1__file_in: ctrl_1__file_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__file_in.v
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	o := flow_shadow_inner_string__file_out{flow_shadow_inner_string__file_in: flow_shadow_inner_string__file_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__file_in.v
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	o := ctrl_2__file_out{ctrl_2__file_in: ctrl_2__file_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__file_in.v
	}
	sinkString(r)
}
