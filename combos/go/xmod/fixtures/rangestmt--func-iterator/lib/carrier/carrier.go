package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSeqflow_iterator_yield__xmod(n int) func(func(int) bool) {rt.P("lib/carrier/carrier.go:7:6 flowSeqflow_iterator_yield__xmod")
	return func(yield func(int) bool) {rt.P("lib/carrier/carrier.go:8:9 func-lit")
		yield(n)
	}
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__xmod(x) {rt.PB("lib/carrier/carrier.go:18:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__xmod(n int) func(func(int) bool) {rt.P("lib/carrier/carrier.go:24:6 flowSeqctrl_1__xmod")
	return func(yield func(int) bool) {rt.P("lib/carrier/carrier.go:25:9 func-lit")
		yield(n)
	}
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:30:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__xmod(x) {rt.PB("lib/carrier/carrier.go:35:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield_string__xmod(n string) func(func(string) bool) {rt.P("lib/carrier/carrier.go:41:6 flowSeqflow_iterator_yield_string__xmod")
	return func(yield func(string) bool) {rt.P("lib/carrier/carrier.go:42:9 func-lit")
		yield(n)
	}
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:47:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__xmod(x) {rt.PB("lib/carrier/carrier.go:52:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqctrl_2__xmod(n string) func(func(string) bool) {rt.P("lib/carrier/carrier.go:58:6 flowSeqctrl_2__xmod")
	return func(yield func(string) bool) {rt.P("lib/carrier/carrier.go:59:9 func-lit")
		yield(n)
	}
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:64:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__xmod(x) {rt.PB("lib/carrier/carrier.go:69:2 range-body")
		r = v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
