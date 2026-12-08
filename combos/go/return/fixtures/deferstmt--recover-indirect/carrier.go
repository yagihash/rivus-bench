package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__file_indirect(a)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:15:6 ctxFileC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__file_indirect(a)
	return r
}
