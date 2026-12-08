package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	var s flowAdderflow_iface_receiver__file = flowImplflow_iface_receiver__file{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	var s flowAdderctrl_1__file = flowImplctrl_1__file{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}
