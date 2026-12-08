package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:26:6 ctxFileC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	return r
}
