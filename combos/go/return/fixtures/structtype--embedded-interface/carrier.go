package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__file_holder{flow_embedded_receiver__file_get: flow_embedded_receiver__file_impl{n: x}}
	r := h.get()
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__file_holder{ctrl_1__file_get: ctrl_1__file_impl{n: x}}
	r := h.get()
	return r
}
