package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:24:6 ctxFileC")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	return r
}
