package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_elided_field__pkg struct{ x, y int }

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	s := []flowPt_flow_elided_field__pkg{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_ctrl_1__pkg struct{ x, y int }

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	s := []flowPt_ctrl_1__pkg{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
}

type flowPt_flow_elided_field_string__pkg struct{ x, y string }

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:25:6 CtxPkgSE")
	s := []flowPt_flow_elided_field_string__pkg{{x: ctxSrc, y: "c20"}}
	r := s[0].x
	sinkString(r)
}

type flowPt_ctrl_2__pkg struct{ x, y string }

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:33:6 CtxPkgSC")
	s := []flowPt_ctrl_2__pkg{{x: "c10", y: ctxSrc}}
	r := s[0].x
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
