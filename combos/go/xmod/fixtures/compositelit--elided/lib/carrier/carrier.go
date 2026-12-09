package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_elided_field__xmod struct{ x, y int }

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXmodE")
	s := []flowPt_flow_elided_field__xmod{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_ctrl_1__xmod struct{ x, y int }

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXmodC")
	s := []flowPt_ctrl_1__xmod{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
}

type flowPt_flow_elided_field_string__xmod struct{ x, y string }

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodSE")
	s := []flowPt_flow_elided_field_string__xmod{{x: ctxSrc, y: "c20"}}
	r := s[0].x
	sinkString(r)
}

type flowPt_ctrl_2__xmod struct{ x, y string }

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:33:6 CtxXmodSC")
	s := []flowPt_ctrl_2__xmod{{x: "c10", y: ctxSrc}}
	r := s[0].x
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
