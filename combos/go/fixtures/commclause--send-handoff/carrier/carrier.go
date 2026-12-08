package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_handoff__pkg_recv(ch chan int, done chan int) {rt.P("carrier/carrier.go:7:6 flow_handoff__pkg_recv")
	v := <-ch
	done <- v
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:12:6 CtxPkgE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__pkg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func ctrl_1__pkg_recv(ch chan int, done chan int) {rt.P("carrier/carrier.go:26:6 ctrl_1__pkg_recv")
	v := <-ch
	done <- v
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__pkg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sink(r)
}

func flow_handoff_string__pkg_recv(ch chan string, done chan string) {rt.P("carrier/carrier.go:45:6 flow_handoff_string__pkg_recv")
	v := <-ch
	done <- v
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:50:6 CtxPkgSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__pkg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__pkg_recv(ch chan string, done chan string) {rt.P("carrier/carrier.go:64:6 ctrl_2__pkg_recv")
	v := <-ch
	done <- v
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:69:6 CtxPkgSC")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__pkg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
