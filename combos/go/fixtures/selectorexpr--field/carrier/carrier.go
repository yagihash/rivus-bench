package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_field_keep__pkg struct{ x, y int }

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	s := flowPt_flow_field_keep__pkg{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_ctrl_1__pkg struct{ x, y int }

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:23:6 CtxPkgC")
	s := flowPt_ctrl_1__pkg{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_flow_field_keep_string__pkg struct{ x, y string }

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:37:6 CtxPkgSE")
	s := flowPt_flow_field_keep_string__pkg{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_ctrl_2__pkg struct{ x, y string }

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:51:6 CtxPkgSC")
	s := flowPt_ctrl_2__pkg{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
