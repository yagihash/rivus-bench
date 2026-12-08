package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__file_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:21:6 ctxFileC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__file_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:35:6 ctxFileSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__file_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:49:6 ctxFileSC")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__file_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}
