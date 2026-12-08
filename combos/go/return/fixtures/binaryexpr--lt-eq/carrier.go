package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x <= y {
		r = 1
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:21:6 ctxFileC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x <= y {
		r = 1
	}
	return r
}
