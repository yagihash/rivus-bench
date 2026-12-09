package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_handoff__xwork_recv(ch chan int, done chan int) {rt.P("lib/carrier/carrier.go:7:6 flow_handoff__xwork_recv")
	v := <-ch
	done <- v
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXworkE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__xwork_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func flow_handoff_string__xwork_recv(ch chan string, done chan string) {rt.P("lib/carrier/carrier.go:26:6 flow_handoff_string__xwork_recv")
	v := <-ch
	done <- v
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXworkSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__xwork_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
