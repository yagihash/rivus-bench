package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSendflow_go_call__xmod(ch chan int, v int) {rt.P("lib/carrier/carrier.go:7:6 flowSendflow_go_call__xmod")
	ch <- v
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXmodE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__xmod(ch, a)
	r := <-ch
	sink(r)
}

func flowSendctrl_1__xmod(ch chan int, v int) {rt.P("lib/carrier/carrier.go:21:6 flowSendctrl_1__xmod")
	ch <- v
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__xmod(ch, a)
	r := <-ch
	sink(r)
}

func flowSendflow_go_call_string__xmod(ch chan string, v string) {rt.P("lib/carrier/carrier.go:35:6 flowSendflow_go_call_string__xmod")
	ch <- v
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:39:6 CtxXmodSE")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__xmod(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendctrl_2__xmod(ch chan string, v string) {rt.P("lib/carrier/carrier.go:49:6 flowSendctrl_2__xmod")
	ch <- v
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:53:6 CtxXmodSC")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__xmod(ch, a)
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
