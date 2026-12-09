package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSendflow_go_call__xwork(ch chan int, v int) {rt.P("lib/carrier/carrier.go:7:6 flowSendflow_go_call__xwork")
	ch <- v
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXworkE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__xwork(ch, a)
	r := <-ch
	sink(r)
}

func flowSendflow_go_call_string__xwork(ch chan string, v string) {rt.P("lib/carrier/carrier.go:21:6 flowSendflow_go_call_string__xwork")
	ch <- v
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:25:6 CtxXworkSE")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__xwork(ch, a)
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
