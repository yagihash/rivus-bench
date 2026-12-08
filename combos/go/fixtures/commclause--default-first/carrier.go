package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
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
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:26:6 ctxFileC")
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
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:45:6 ctxFileSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:64:6 ctxFileSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}
