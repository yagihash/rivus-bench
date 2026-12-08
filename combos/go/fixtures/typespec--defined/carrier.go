package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__file(x)
	r := n.val()
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:16:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__file(x)
	r := n.val()
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:25:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__file(x)
	r := n.val()
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:34:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__file(x)
	r := n.val()
	sinkString(r)
}
