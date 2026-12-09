package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_field_keep__xmod struct{ x, y int }

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXmodE")
	s := flowPt_flow_field_keep__xmod{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_ctrl_1__xmod struct{ x, y int }

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:23:6 CtxXmodC")
	s := flowPt_ctrl_1__xmod{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_flow_field_keep_string__xmod struct{ x, y string }

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:37:6 CtxXmodSE")
	s := flowPt_flow_field_keep_string__xmod{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_ctrl_2__xmod struct{ x, y string }

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:51:6 CtxXmodSC")
	s := flowPt_ctrl_2__xmod{x: "c10", y: ctxSrc}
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
