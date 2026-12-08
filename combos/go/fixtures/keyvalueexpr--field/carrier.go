package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	s := flowPt_flow_field_key__file{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:13:6 ctxFileC")
	s := flowPt_ctrl_1__file{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:19:6 ctxFileSE")
	s := flowPt_flow_field_key_string__file{y: ctxSrc, x: "c20"}
	r := s.y
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSC")
	s := flowPt_ctrl_2__file{y: "c10", x: ctxSrc}
	r := s.y
	sinkString(r)
}
