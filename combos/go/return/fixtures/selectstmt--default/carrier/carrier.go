package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	case v := <-ch:
		r = v
	default:
		r = -5
	}
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:25:6 CtxPkgC")
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	case v := <-ch:
		r = v
	default:
		r = -5
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
