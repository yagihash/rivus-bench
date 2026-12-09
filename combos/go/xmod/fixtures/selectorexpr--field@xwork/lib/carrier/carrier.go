package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_field_keep__xwork struct{ x, y int }

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:9:6 CtxXworkE")
	s := flowPt_flow_field_keep__xwork{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_flow_field_keep_string__xwork struct{ x, y string }

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:23:6 CtxXworkSE")
	s := flowPt_flow_field_keep_string__xwork{x: ctxSrc, y: "c20"}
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
