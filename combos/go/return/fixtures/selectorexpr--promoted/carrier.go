package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	o := flowOuter_flow_promoted_keep__file{flowInner_flow_promoted_keep__file: flowInner_flow_promoted_keep__file{v: ctxSrc}, w: 20}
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
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:22:6 ctxFileC")
	o := flowOuter_ctrl_1__file{flowInner_ctrl_1__file: flowInner_ctrl_1__file{v: 10}, w: ctxSrc}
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
	return r
}
