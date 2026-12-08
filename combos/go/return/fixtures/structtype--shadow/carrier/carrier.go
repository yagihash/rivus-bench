package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_shadow_inner__pkg_in struct{ v int }

type flow_shadow_inner__pkg_out struct {
	flow_shadow_inner__pkg_in
	v int
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	o := flow_shadow_inner__pkg_out{flow_shadow_inner__pkg_in: flow_shadow_inner__pkg_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__pkg_in.v
	}
	return r
}

type ctrl_1__pkg_in struct{ v int }

type ctrl_1__pkg_out struct {
	ctrl_1__pkg_in
	v int
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:32:6 CtxPkgC")
	o := ctrl_1__pkg_out{ctrl_1__pkg_in: ctrl_1__pkg_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__pkg_in.v
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
