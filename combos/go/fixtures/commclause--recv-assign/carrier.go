package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	ch := make(chan string, 1)
	a := ctxSrc
	v := "c20"
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	ch := make(chan string, 1)
	a := "c10"
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}
