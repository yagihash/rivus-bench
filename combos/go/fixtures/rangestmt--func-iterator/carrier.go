package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__file(x) {rt.PB("carrier.go:12:2 range-body")
		r = v
	}
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__file(x) {rt.PB("carrier.go:23:2 range-body")
		r = v
	}
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:29:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__file(x) {rt.PB("carrier.go:34:2 range-body")
		r = v
	}
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:40:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__file(x) {rt.PB("carrier.go:45:2 range-body")
		r = v
	}
	sinkString(r)
}
