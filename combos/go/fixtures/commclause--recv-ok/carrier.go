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
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:29:6 ctxFileC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:51:6 ctxFileSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:73:6 ctxFileSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}
