package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:21:6 ctxFileC")
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	}
	return r
}
