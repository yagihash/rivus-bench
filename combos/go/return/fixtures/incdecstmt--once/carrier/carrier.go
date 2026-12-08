package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

var flowCalls int

func flowIdx() int {rt.P("carrier/carrier.go:9:6 flowIdx")
	flowCalls++
	return 0
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:23:6 CtxPkgC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
