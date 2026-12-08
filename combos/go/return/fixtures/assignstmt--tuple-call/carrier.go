package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__file_pair(p, q)
	_ = b
	return a
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:17:6 ctxFileC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__file_pair(p, q)
	_ = b
	return a
}
