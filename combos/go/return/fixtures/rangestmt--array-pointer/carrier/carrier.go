package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:21:6 CtxPkgC")
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
