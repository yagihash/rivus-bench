package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	a := [2]int{ctxSrc, 20}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:18:6 ctxFileC")
	a := [2]int{10, ctxSrc}
	t := a[:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := a[0]
	return r
}
