package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowPtr_flow_receiver_keep__pkg struct{ n int }

func (c *flowPtr_flow_receiver_keep__pkg) set(v int) {rt.P("carrier/carrier.go:9:43 flowPtr_flow_receiver_keep__pkg.set")
	c.n = v
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	c := flowPtr_flow_receiver_keep__pkg{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

type flowPtr_ctrl_1__pkg struct{ n int }

func (c *flowPtr_ctrl_1__pkg) set(v int) {rt.P("carrier/carrier.go:27:31 flowPtr_ctrl_1__pkg.set")
	c.n = v
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	c := flowPtr_ctrl_1__pkg{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
