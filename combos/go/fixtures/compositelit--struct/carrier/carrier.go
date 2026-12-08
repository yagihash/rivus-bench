package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_struct_first__pkg struct{ x, y int }

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	s := flowPt_flow_struct_first__pkg{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_ctrl_1__pkg struct{ x, y int }

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:22:6 CtxPkgC")
	s := flowPt_ctrl_1__pkg{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_flow_struct_first_string__pkg struct{ x, y string }

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:35:6 CtxPkgSE")
	s := flowPt_flow_struct_first_string__pkg{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_ctrl_2__pkg struct{ x, y string }

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:48:6 CtxPkgSC")
	s := flowPt_ctrl_2__pkg{x: "c10", y: "c20"}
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
