package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__file(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__file(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	ch := make(chan string)
	a := ctxSrc
	go flowSendflow_go_args_at_statement_string__file(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	ch := make(chan string)
	a := "c10"
	go flowSendctrl_2__file(ch, a)
	a = ctxSrc
	r := <-ch
	sinkString(r)
}
