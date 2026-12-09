package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPtr_flow_receiver_keep__xmod struct{ n int }

func (c *flowPtr_flow_receiver_keep__xmod) set(v int) {rt.P("lib/carrier/carrier.go:9:44 flowPtr_flow_receiver_keep__xmod.set")
	c.n = v
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXmodE")
	c := flowPtr_flow_receiver_keep__xmod{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_ctrl_1__xmod struct{ n int }

func (c *flowPtr_ctrl_1__xmod) set(v int) {rt.P("lib/carrier/carrier.go:27:32 flowPtr_ctrl_1__xmod.set")
	c.n = v
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:31:6 CtxXmodC")
	c := flowPtr_ctrl_1__xmod{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_keep_string__xmod struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__xmod) set(v string) {rt.P("lib/carrier/carrier.go:45:51 flowPtr_flow_receiver_keep_string__xmod.set")
	c.n = v
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodSE")
	c := flowPtr_flow_receiver_keep_string__xmod{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_ctrl_2__xmod struct{ n string }

func (c *flowPtr_ctrl_2__xmod) set(v string) {rt.P("lib/carrier/carrier.go:63:32 flowPtr_ctrl_2__xmod.set")
	c.n = v
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:67:6 CtxXmodSC")
	c := flowPtr_ctrl_2__xmod{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
