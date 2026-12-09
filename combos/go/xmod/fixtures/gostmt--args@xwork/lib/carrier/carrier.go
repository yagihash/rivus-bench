package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSendflow_go_args_at_statement__xwork(ch chan int, v int) {rt.P("lib/carrier/carrier.go:7:6 flowSendflow_go_args_at_statement__xwork")
	ch <- v
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXworkE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__xwork(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendflow_go_args_at_statement_string__xwork(ch chan string, v string) {rt.P("lib/carrier/carrier.go:20:6 flowSendflow_go_args_at_statement_string__xwork")
	ch <- v
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:24:6 CtxXworkSE")
	ch := make(chan string)
	a := ctxSrc
	go flowSendflow_go_args_at_statement_string__xwork(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
