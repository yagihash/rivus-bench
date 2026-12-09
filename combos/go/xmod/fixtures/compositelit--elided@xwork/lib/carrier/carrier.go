package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_elided_field__xwork struct{ x, y int }

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXworkE")
	s := []flowPt_flow_elided_field__xwork{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_flow_elided_field_string__xwork struct{ x, y string }

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:17:6 CtxXworkSE")
	s := []flowPt_flow_elided_field_string__xwork{{x: ctxSrc, y: "c20"}}
	r := s[0].x
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
