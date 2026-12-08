package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:7:6 CtxPkgE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	return m[0]
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	return m[0]
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
