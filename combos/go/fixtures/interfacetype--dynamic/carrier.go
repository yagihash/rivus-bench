package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__file_get = flow_dynamic_first__file_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__file_y{n: y}
	}
	r := i.get()
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__file_get = ctrl_1__file_x{n: x}
	if rt.D() {
		i = ctrl_1__file_y{n: y}
	}
	r := i.get()
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:33:6 ctxFileSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__file_get = flow_dynamic_first_string__file_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__file_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:46:6 ctxFileSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__file_get = ctrl_2__file_x{n: x}
	if rt.D() {
		i = ctrl_2__file_y{n: y}
	}
	r := i.get()
	sinkString(r)
}
