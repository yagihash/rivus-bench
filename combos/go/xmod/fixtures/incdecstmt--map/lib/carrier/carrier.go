package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXmodE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
