package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__file{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__file)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__file{n: x}
	s, ok := i.(flowGetter_ctrl_1__file)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:33:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__file{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__file)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:46:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__file{n: x}
	s, ok := i.(flowGetter_ctrl_2__file)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}
