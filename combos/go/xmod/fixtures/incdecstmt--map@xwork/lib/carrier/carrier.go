package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:7:6 CtxXworkE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
