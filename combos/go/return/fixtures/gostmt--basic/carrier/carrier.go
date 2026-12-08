package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSendflow_go_call__pkg(ch chan int, v int) {rt.P("carrier/carrier.go:7:6 flowSendflow_go_call__pkg")
	ch <- v
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__pkg(ch, a)
	r := <-ch
	return r
}

func flowSendctrl_1__pkg(ch chan int, v int) {rt.P("carrier/carrier.go:21:6 flowSendctrl_1__pkg")
	ch <- v
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:25:6 CtxPkgC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__pkg(ch, a)
	r := <-ch
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
