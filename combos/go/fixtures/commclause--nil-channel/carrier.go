package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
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
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:22:6 ctxFileC")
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
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSE")
	var none chan string
	ch := make(chan string, 1)
	a := ctxSrc
	ch <- a
	r := ""
	select {
	case v := <-none:
		r = v + "c20"
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:52:6 ctxFileSC")
	var none chan string
	ch := make(chan string, 1)
	a := "c10"
	ch <- a
	r := ""
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	sinkString(r)
}
