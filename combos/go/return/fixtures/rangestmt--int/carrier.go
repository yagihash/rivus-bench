package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileI")
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:19:6 ctxFileC")
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	return r
}
