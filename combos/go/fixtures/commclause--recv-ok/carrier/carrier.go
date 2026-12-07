package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:7:6 CtxPkgE")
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:29:6 CtxPkgC")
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

func sink(v int) { rt.Sink(v) }
