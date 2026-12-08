package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__file_holder{g: flow_holder_receiver__file_impl{n: x}}
	r := h.g.get()
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__file_holder{g: ctrl_1__file_impl{n: x}}
	r := h.g.get()
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_holder_receiver_string__file_holder{g: flow_holder_receiver_string__file_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__file_holder{g: ctrl_2__file_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}
