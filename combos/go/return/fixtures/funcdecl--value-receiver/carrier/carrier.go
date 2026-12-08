package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowVal_flow_receiver_copy__pkg struct{ n int }

func (c flowVal_flow_receiver_copy__pkg) get() int {rt.P("carrier/carrier.go:9:42 flowVal_flow_receiver_copy__pkg.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__pkg) bump(d int) int {rt.P("carrier/carrier.go:13:42 flowVal_flow_receiver_copy__pkg.bump")
	c.n += d
	return c.n
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:18:6 CtxPkgE")
	c := flowVal_flow_receiver_copy__pkg{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

type flowVal_ctrl_1__pkg struct{ n int }

func (c flowVal_ctrl_1__pkg) get() int {rt.P("carrier/carrier.go:31:30 flowVal_ctrl_1__pkg.get")
	return c.n
}

func (c flowVal_ctrl_1__pkg) bump(d int) int {rt.P("carrier/carrier.go:35:30 flowVal_ctrl_1__pkg.bump")
	c.n += d
	return c.n
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:40:6 CtxPkgC")
	c := flowVal_ctrl_1__pkg{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
