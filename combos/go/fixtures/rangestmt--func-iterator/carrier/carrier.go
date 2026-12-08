package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowSeqflow_iterator_yield__pkg(n int) func(func(int) bool) {rt.P("carrier/carrier.go:7:6 flowSeqflow_iterator_yield__pkg")
	return func(yield func(int) bool) {rt.P("carrier/carrier.go:8:9 func-lit")
		yield(n)
	}
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__pkg(x) {rt.PB("carrier/carrier.go:18:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__pkg(n int) func(func(int) bool) {rt.P("carrier/carrier.go:24:6 flowSeqctrl_1__pkg")
	return func(yield func(int) bool) {rt.P("carrier/carrier.go:25:9 func-lit")
		yield(n)
	}
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:30:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__pkg(x) {rt.PB("carrier/carrier.go:35:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield_string__pkg(n string) func(func(string) bool) {rt.P("carrier/carrier.go:41:6 flowSeqflow_iterator_yield_string__pkg")
	return func(yield func(string) bool) {rt.P("carrier/carrier.go:42:9 func-lit")
		yield(n)
	}
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:47:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__pkg(x) {rt.PB("carrier/carrier.go:52:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqctrl_2__pkg(n string) func(func(string) bool) {rt.P("carrier/carrier.go:58:6 flowSeqctrl_2__pkg")
	return func(yield func(string) bool) {rt.P("carrier/carrier.go:59:9 func-lit")
		yield(n)
	}
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:64:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__pkg(x) {rt.PB("carrier/carrier.go:69:2 range-body")
		r = v
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
