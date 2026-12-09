package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_struct_first__xmod struct{ x, y int }

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXmodE")
	s := flowPt_flow_struct_first__xmod{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_ctrl_1__xmod struct{ x, y int }

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:22:6 CtxXmodC")
	s := flowPt_ctrl_1__xmod{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_flow_struct_first_string__xmod struct{ x, y string }

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:35:6 CtxXmodSE")
	s := flowPt_flow_struct_first_string__xmod{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_ctrl_2__xmod struct{ x, y string }

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:48:6 CtxXmodSC")
	s := flowPt_ctrl_2__xmod{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
