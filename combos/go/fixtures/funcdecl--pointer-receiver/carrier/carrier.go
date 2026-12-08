package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPtr_flow_receiver_keep__pkg struct{ n int }

func (c *flowPtr_flow_receiver_keep__pkg) set(v int) {rt.P("carrier/carrier.go:9:43 flowPtr_flow_receiver_keep__pkg.set")
	c.n = v
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	c := flowPtr_flow_receiver_keep__pkg{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_ctrl_1__pkg struct{ n int }

func (c *flowPtr_ctrl_1__pkg) set(v int) {rt.P("carrier/carrier.go:27:31 flowPtr_ctrl_1__pkg.set")
	c.n = v
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	c := flowPtr_ctrl_1__pkg{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_keep_string__pkg struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__pkg) set(v string) {rt.P("carrier/carrier.go:45:50 flowPtr_flow_receiver_keep_string__pkg.set")
	c.n = v
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:49:6 CtxPkgSE")
	c := flowPtr_flow_receiver_keep_string__pkg{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_ctrl_2__pkg struct{ n string }

func (c *flowPtr_ctrl_2__pkg) set(v string) {rt.P("carrier/carrier.go:63:31 flowPtr_ctrl_2__pkg.set")
	c.n = v
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:67:6 CtxPkgSC")
	c := flowPtr_ctrl_2__pkg{n: "c10"}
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
