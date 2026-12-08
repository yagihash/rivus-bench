package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	p := &flowPt_flow_address_field__file{x: ctxSrc, y: 20}
	r := p.x
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:13:6 ctxFileC")
	p := &flowPt_ctrl_1__file{x: 10, y: ctxSrc}
	r := p.x
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:19:6 ctxFileSE")
	p := &flowPt_flow_address_field_string__file{x: ctxSrc, y: "c20"}
	r := p.x
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSC")
	p := &flowPt_ctrl_2__file{x: "c10", y: ctxSrc}
	r := p.x
	sinkString(r)
}
