package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	in := &flow_pointer_keep__file_in{v: ctxSrc}
	o := flow_pointer_keep__file_out{flow_pointer_keep__file_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileC")
	in := &ctrl_1__file_in{v: 10}
	o := ctrl_1__file_out{ctrl_1__file_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}
