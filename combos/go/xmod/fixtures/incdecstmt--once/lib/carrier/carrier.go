package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

var flowCalls int

func flowIdx() int {rt.P("lib/carrier/carrier.go:9:6 flowIdx")
	flowCalls++
	return 0
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
