package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	case v := <-ch:
		r = v
	default:
		r = -5
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:25:6 ctxFileC")
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	case v := <-ch:
		r = v
	default:
		r = -5
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSE")
	ch := make(chan string, 1)
	a := ctxSrc
	u := "c20"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	case v := <-ch:
		r = v
	default:
		r = "mark"
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:61:6 ctxFileSC")
	ch := make(chan string, 1)
	a := "c10"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	case v := <-ch:
		r = v
	default:
		r = "mark"
	}
	sinkString(r)
}
