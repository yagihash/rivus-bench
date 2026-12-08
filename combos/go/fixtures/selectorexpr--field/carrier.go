package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	s := flowPt_flow_field_keep__file{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	s := flowPt_ctrl_1__file{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSE")
	s := flowPt_flow_field_keep_string__file{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSC")
	s := flowPt_ctrl_2__file{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}
