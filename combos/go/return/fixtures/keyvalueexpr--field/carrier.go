package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	s := flowPt_flow_field_key__file{y: ctxSrc, x: 20}
	r := s.y
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:13:6 ctxFileC")
	s := flowPt_ctrl_1__file{y: 10, x: ctxSrc}
	r := s.y
	return r
}
