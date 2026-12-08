package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileI")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}
