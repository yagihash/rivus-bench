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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:18:6 CtxPkgE")
	c := flowVal_flow_receiver_copy__pkg{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__pkg struct{ n int }

func (c flowVal_ctrl_1__pkg) get() int {rt.P("carrier/carrier.go:31:30 flowVal_ctrl_1__pkg.get")
	return c.n
}

func (c flowVal_ctrl_1__pkg) bump(d int) int {rt.P("carrier/carrier.go:35:30 flowVal_ctrl_1__pkg.bump")
	c.n += d
	return c.n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:40:6 CtxPkgC")
	c := flowVal_ctrl_1__pkg{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy_string__pkg struct{ n string }

func (c flowVal_flow_receiver_copy_string__pkg) get() string {rt.P("carrier/carrier.go:53:49 flowVal_flow_receiver_copy_string__pkg.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__pkg) bump(d string) string {rt.P("carrier/carrier.go:57:49 flowVal_flow_receiver_copy_string__pkg.bump")
	c.n += d
	return c.n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:62:6 CtxPkgSE")
	c := flowVal_flow_receiver_copy_string__pkg{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_ctrl_2__pkg struct{ n string }

func (c flowVal_ctrl_2__pkg) get() string {rt.P("carrier/carrier.go:75:30 flowVal_ctrl_2__pkg.get")
	return c.n
}

func (c flowVal_ctrl_2__pkg) bump(d string) string {rt.P("carrier/carrier.go:79:30 flowVal_ctrl_2__pkg.bump")
	c.n += d
	return c.n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:84:6 CtxPkgSC")
	c := flowVal_ctrl_2__pkg{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
