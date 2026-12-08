package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_elided_field__pkg struct{ x, y int }

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	s := []flowPt_flow_elided_field__pkg{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

type flowPt_ctrl_1__pkg struct{ x, y int }

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	s := []flowPt_ctrl_1__pkg{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
