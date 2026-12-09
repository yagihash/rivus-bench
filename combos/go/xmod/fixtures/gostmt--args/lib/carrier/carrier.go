package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSendflow_go_args_at_statement__xmod(ch chan int, v int) {rt.P("lib/carrier/carrier.go:7:6 flowSendflow_go_args_at_statement__xmod")
	ch <- v
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXmodE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__xmod(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendctrl_1__xmod(ch chan int, v int) {rt.P("lib/carrier/carrier.go:20:6 flowSendctrl_1__xmod")
	ch <- v
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__xmod(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func flowSendflow_go_args_at_statement_string__xmod(ch chan string, v string) {rt.P("lib/carrier/carrier.go:33:6 flowSendflow_go_args_at_statement_string__xmod")
	ch <- v
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSE")
	ch := make(chan string)
	a := ctxSrc
	go flowSendflow_go_args_at_statement_string__xmod(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
}

func flowSendctrl_2__xmod(ch chan string, v string) {rt.P("lib/carrier/carrier.go:46:6 flowSendctrl_2__xmod")
	ch <- v
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:50:6 CtxXmodSC")
	ch := make(chan string)
	a := "c10"
	go flowSendctrl_2__xmod(ch, a)
	a = ctxSrc
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
