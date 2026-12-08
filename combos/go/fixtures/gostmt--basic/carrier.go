package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__file(ch, a)
	r := <-ch
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:17:6 ctxFileC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__file(ch, a)
	r := <-ch
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:27:6 ctxFileSE")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__file(ch, a)
	r := <-ch
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:37:6 ctxFileSC")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__file(ch, a)
	r := <-ch
	sinkString(r)
}
