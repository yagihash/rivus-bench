package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:27:6 CtxXmodC")
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:47:6 CtxXmodSE")
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:67:6 CtxXmodSC")
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
