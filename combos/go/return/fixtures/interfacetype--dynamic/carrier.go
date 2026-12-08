package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__file_get = flow_dynamic_first__file_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__file_y{n: y}
	}
	r := i.get()
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__file_get = ctrl_1__file_x{n: x}
	if rt.D() {
		i = ctrl_1__file_y{n: y}
	}
	r := i.get()
	return r
}
