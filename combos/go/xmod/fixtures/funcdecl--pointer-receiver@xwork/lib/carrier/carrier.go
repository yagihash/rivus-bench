package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPtr_flow_receiver_keep__xwork struct{ n int }

func (c *flowPtr_flow_receiver_keep__xwork) set(v int) {rt.P("lib/carrier/carrier.go:9:45 flowPtr_flow_receiver_keep__xwork.set")
	c.n = v
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXworkE")
	c := flowPtr_flow_receiver_keep__xwork{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_keep_string__xwork struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__xwork) set(v string) {rt.P("lib/carrier/carrier.go:27:52 flowPtr_flow_receiver_keep_string__xwork.set")
	c.n = v
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXworkSE")
	c := flowPtr_flow_receiver_keep_string__xwork{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
