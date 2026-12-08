package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSendflow_go_args_at_statement__pkg(ch chan int, v int) {rt.P("carrier/carrier.go:7:6 flowSendflow_go_args_at_statement__pkg")
	ch <- v
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__pkg(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendctrl_1__pkg(ch chan int, v int) {rt.P("carrier/carrier.go:20:6 flowSendctrl_1__pkg")
	ch <- v
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:24:6 CtxPkgC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__pkg(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func flowSendflow_go_args_at_statement_string__pkg(ch chan string, v string) {rt.P("carrier/carrier.go:33:6 flowSendflow_go_args_at_statement_string__pkg")
	ch <- v
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSE")
	ch := make(chan string)
	a := ctxSrc
	go flowSendflow_go_args_at_statement_string__pkg(ch, a)
	a = "c20"
	r := <-ch
	sinkString(r)
}

func flowSendctrl_2__pkg(ch chan string, v string) {rt.P("carrier/carrier.go:46:6 flowSendctrl_2__pkg")
	ch <- v
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:50:6 CtxPkgSC")
	ch := make(chan string)
	a := "c10"
	go flowSendctrl_2__pkg(ch, a)
	a = ctxSrc
	r := <-ch
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
