package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__file(ch, a)
	r := <-ch
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:17:6 ctxFileC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__file(ch, a)
	r := <-ch
	return r
}
