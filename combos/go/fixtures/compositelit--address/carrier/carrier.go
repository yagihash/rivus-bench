package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPt_flow_address_field__pkg struct{ x, y int }

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:9:6 CtxPkgE")
	p := &flowPt_flow_address_field__pkg{x: ctxSrc, y: 20}
	r := p.x
	sink(r)
}

type flowPt_ctrl_1__pkg struct{ x, y int }

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:17:6 CtxPkgC")
	p := &flowPt_ctrl_1__pkg{x: 10, y: ctxSrc}
	r := p.x
	sink(r)
}

type flowPt_flow_address_field_string__pkg struct{ x, y string }

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:25:6 CtxPkgSE")
	p := &flowPt_flow_address_field_string__pkg{x: ctxSrc, y: "c20"}
	r := p.x
	sinkString(r)
}

type flowPt_ctrl_2__pkg struct{ x, y string }

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:33:6 CtxPkgSC")
	p := &flowPt_ctrl_2__pkg{x: "c10", y: ctxSrc}
	r := p.x
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
