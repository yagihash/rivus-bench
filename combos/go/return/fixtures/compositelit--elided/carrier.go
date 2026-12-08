package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	s := []flowPt_flow_elided_field__file{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:13:6 ctxFileC")
	s := []flowPt_ctrl_1__file{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}
