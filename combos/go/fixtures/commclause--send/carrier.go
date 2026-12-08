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
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:24:6 ctxFileC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:41:6 ctxFileSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:58:6 ctxFileSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	sinkString(r)
}
