package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	var s flowAdderflow_iface_receiver__file = flowImplflow_iface_receiver__file{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	var s flowAdderctrl_1__file = flowImplctrl_1__file{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	var s flowAdderflow_iface_receiver_string__file = flowImplflow_iface_receiver_string__file{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	var s flowAdderctrl_2__file = flowImplctrl_2__file{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}
