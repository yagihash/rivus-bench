package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__file{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__file)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__file{n: x}
	s, ok := i.(flowGetter_ctrl_1__file)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}
