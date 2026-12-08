package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__file(ch, a)
	a = 20
	r := <-ch
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__file(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}
