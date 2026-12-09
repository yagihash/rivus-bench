package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_pointer_keep__xmod_in struct{ v int }

type flow_pointer_keep__xmod_out struct{ *flow_pointer_keep__xmod_in }

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXmodE")
	in := &flow_pointer_keep__xmod_in{v: ctxSrc}
	o := flow_pointer_keep__xmod_out{flow_pointer_keep__xmod_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type ctrl_1__xmod_in struct{ v int }

type ctrl_1__xmod_out struct{ *ctrl_1__xmod_in }

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodC")
	in := &ctrl_1__xmod_in{v: 10}
	o := ctrl_1__xmod_out{ctrl_1__xmod_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type flow_pointer_keep_string__xmod_in struct{ v string }

type flow_pointer_keep_string__xmod_out struct{ *flow_pointer_keep_string__xmod_in }

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:45:6 CtxXmodSE")
	in := &flow_pointer_keep_string__xmod_in{v: ctxSrc}
	o := flow_pointer_keep_string__xmod_out{flow_pointer_keep_string__xmod_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

type ctrl_2__xmod_in struct{ v string }

type ctrl_2__xmod_out struct{ *ctrl_2__xmod_in }

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:62:6 CtxXmodSC")
	in := &ctrl_2__xmod_in{v: "c10"}
	o := ctrl_2__xmod_out{ctrl_2__xmod_in: in}
	c := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
