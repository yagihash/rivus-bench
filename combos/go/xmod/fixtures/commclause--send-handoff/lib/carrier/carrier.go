package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_handoff__xmod_recv(ch chan int, done chan int) {rt.P("lib/carrier/carrier.go:7:6 flow_handoff__xmod_recv")
	v := <-ch
	done <- v
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXmodE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__xmod_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func ctrl_1__xmod_recv(ch chan int, done chan int) {rt.P("lib/carrier/carrier.go:26:6 ctrl_1__xmod_recv")
	v := <-ch
	done <- v
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__xmod_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func flow_handoff_string__xmod_recv(ch chan string, done chan string) {rt.P("lib/carrier/carrier.go:45:6 flow_handoff_string__xmod_recv")
	v := <-ch
	done <- v
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:50:6 CtxXmodSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__xmod_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__xmod_recv(ch chan string, done chan string) {rt.P("lib/carrier/carrier.go:64:6 ctrl_2__xmod_recv")
	v := <-ch
	done <- v
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:69:6 CtxXmodSC")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__xmod_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
