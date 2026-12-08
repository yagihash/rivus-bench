package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__file_work(&x, a)
	return x
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__file_work(&x, a)
	return x
}
