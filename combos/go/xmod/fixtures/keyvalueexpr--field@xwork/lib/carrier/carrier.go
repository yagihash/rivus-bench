package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_field_key__xwork struct{ x, y int }

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXworkE")
	s := flowPt_flow_field_key__xwork{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

type flowPt_flow_field_key_string__xwork struct{ x, y string }

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:17:6 CtxXworkSE")
	s := flowPt_flow_field_key_string__xwork{y: ctxSrc, x: "c20"}
	r := s.y
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
