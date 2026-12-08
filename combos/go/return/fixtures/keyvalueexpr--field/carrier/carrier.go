package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_field_key__pkg struct{ x, y int }

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	s := flowPt_flow_field_key__pkg{y: ctxSrc, x: 20}
	r := s.y
	return r
}

type flowPt_ctrl_1__pkg struct{ x, y int }

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	s := flowPt_ctrl_1__pkg{y: 10, x: ctxSrc}
	r := s.y
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
