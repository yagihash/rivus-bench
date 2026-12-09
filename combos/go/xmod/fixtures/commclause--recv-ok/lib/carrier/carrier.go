package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:51:6 CtxXmodSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:73:6 CtxXmodSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
