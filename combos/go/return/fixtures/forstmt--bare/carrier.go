package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	return r
}

func ctxFileI(ctxSrc int) int {rt.P("carrier.go:24:6 ctxFileI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:41:6 ctxFileC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	return r
}
