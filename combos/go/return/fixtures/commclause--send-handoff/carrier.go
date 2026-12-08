package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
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
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:21:6 ctxFileC")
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
	return r
}
