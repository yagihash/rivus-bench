package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:22:6 ctxFileC")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	return r
}
