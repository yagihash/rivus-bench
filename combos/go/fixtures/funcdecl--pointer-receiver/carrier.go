package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:7:6 ctxFileE")
	c := flowPtr_flow_receiver_keep__file{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	c := flowPtr_ctrl_1__file{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:31:6 ctxFileSE")
	c := flowPtr_flow_receiver_keep_string__file{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:43:6 ctxFileSC")
	c := flowPtr_ctrl_2__file{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}
