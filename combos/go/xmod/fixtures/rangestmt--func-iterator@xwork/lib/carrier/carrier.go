package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSeqflow_iterator_yield__xwork(n int) func(func(int) bool) {rt.P("lib/carrier/carrier.go:7:6 flowSeqflow_iterator_yield__xwork")
	return func(yield func(int) bool) {rt.P("lib/carrier/carrier.go:8:9 func-lit")
		yield(n)
	}
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__xwork(x) {rt.PB("lib/carrier/carrier.go:18:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield_string__xwork(n string) func(func(string) bool) {rt.P("lib/carrier/carrier.go:24:6 flowSeqflow_iterator_yield_string__xwork")
	return func(yield func(string) bool) {rt.P("lib/carrier/carrier.go:25:9 func-lit")
		yield(n)
	}
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:30:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__xwork(x) {rt.PB("lib/carrier/carrier.go:35:2 range-body")
		r = v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
