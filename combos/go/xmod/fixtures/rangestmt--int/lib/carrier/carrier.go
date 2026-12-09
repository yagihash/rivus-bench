package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodI(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodI")
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:19:6 CtxXmodC")
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
