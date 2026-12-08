package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	p := &flowPt_flow_address_field__file{x: ctxSrc, y: 20}
	r := p.x
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:13:6 ctxFileC")
	p := &flowPt_ctrl_1__file{x: 10, y: ctxSrc}
	r := p.x
	return r
}
