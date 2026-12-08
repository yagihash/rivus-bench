package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_address_field__pkg struct{ x, y int }

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	p := &flowPt_flow_address_field__pkg{x: ctxSrc, y: 20}
	r := p.x
	return r
}

type flowPt_ctrl_1__pkg struct{ x, y int }

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	p := &flowPt_ctrl_1__pkg{x: 10, y: ctxSrc}
	r := p.x
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
