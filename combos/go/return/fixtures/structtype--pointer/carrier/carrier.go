package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_pointer_keep__pkg_in struct{ v int }

type flow_pointer_keep__pkg_out struct{ *flow_pointer_keep__pkg_in }

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	in := &flow_pointer_keep__pkg_in{v: ctxSrc}
	o := flow_pointer_keep__pkg_out{flow_pointer_keep__pkg_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

type ctrl_1__pkg_in struct{ v int }

type ctrl_1__pkg_out struct{ *ctrl_1__pkg_in }

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:28:6 CtxPkgC")
	in := &ctrl_1__pkg_in{v: 10}
	o := ctrl_1__pkg_out{ctrl_1__pkg_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
