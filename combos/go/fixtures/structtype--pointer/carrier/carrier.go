package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_pointer_keep__pkg_in struct{ v int }

type flow_pointer_keep__pkg_out struct{ *flow_pointer_keep__pkg_in }

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	in := &flow_pointer_keep__pkg_in{v: ctxSrc}
	o := flow_pointer_keep__pkg_out{flow_pointer_keep__pkg_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type ctrl_1__pkg_in struct{ v int }

type ctrl_1__pkg_out struct{ *ctrl_1__pkg_in }

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:28:6 CtxPkgC")
	in := &ctrl_1__pkg_in{v: 10}
	o := ctrl_1__pkg_out{ctrl_1__pkg_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type flow_pointer_keep_string__pkg_in struct{ v string }

type flow_pointer_keep_string__pkg_out struct{ *flow_pointer_keep_string__pkg_in }

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:45:6 CtxPkgSE")
	in := &flow_pointer_keep_string__pkg_in{v: ctxSrc}
	o := flow_pointer_keep_string__pkg_out{flow_pointer_keep_string__pkg_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

type ctrl_2__pkg_in struct{ v string }

type ctrl_2__pkg_out struct{ *ctrl_2__pkg_in }

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:62:6 CtxPkgSC")
	in := &ctrl_2__pkg_in{v: "c10"}
	o := ctrl_2__pkg_out{ctrl_2__pkg_in: in}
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
