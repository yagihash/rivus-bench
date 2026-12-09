package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_field_key__xmod struct{ x, y int }

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXmodE")
	s := flowPt_flow_field_key__xmod{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

type flowPt_ctrl_1__xmod struct{ x, y int }

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXmodC")
	s := flowPt_ctrl_1__xmod{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
}

type flowPt_flow_field_key_string__xmod struct{ x, y string }

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodSE")
	s := flowPt_flow_field_key_string__xmod{y: ctxSrc, x: "c20"}
	r := s.y
	sinkString(r)
}

type flowPt_ctrl_2__xmod struct{ x, y string }

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:33:6 CtxXmodSC")
	s := flowPt_ctrl_2__xmod{y: "c10", x: ctxSrc}
	r := s.y
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
