package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	acc := flowAccflow_method_receiver__file{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	acc := flowAccctrl_1__file{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return r
}
