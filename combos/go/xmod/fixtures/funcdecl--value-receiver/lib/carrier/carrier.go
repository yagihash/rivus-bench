package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowVal_flow_receiver_copy__xmod struct{ n int }

func (c flowVal_flow_receiver_copy__xmod) get() int {rt.P("lib/carrier/carrier.go:9:43 flowVal_flow_receiver_copy__xmod.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__xmod) bump(d int) int {rt.P("lib/carrier/carrier.go:13:43 flowVal_flow_receiver_copy__xmod.bump")
	c.n += d
	return c.n
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXmodE")
	c := flowVal_flow_receiver_copy__xmod{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__xmod struct{ n int }

func (c flowVal_ctrl_1__xmod) get() int {rt.P("lib/carrier/carrier.go:31:31 flowVal_ctrl_1__xmod.get")
	return c.n
}

func (c flowVal_ctrl_1__xmod) bump(d int) int {rt.P("lib/carrier/carrier.go:35:31 flowVal_ctrl_1__xmod.bump")
	c.n += d
	return c.n
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodC")
	c := flowVal_ctrl_1__xmod{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy_string__xmod struct{ n string }

func (c flowVal_flow_receiver_copy_string__xmod) get() string {rt.P("lib/carrier/carrier.go:53:50 flowVal_flow_receiver_copy_string__xmod.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__xmod) bump(d string) string {rt.P("lib/carrier/carrier.go:57:50 flowVal_flow_receiver_copy_string__xmod.bump")
	c.n += d
	return c.n
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:62:6 CtxXmodSE")
	c := flowVal_flow_receiver_copy_string__xmod{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

type flowVal_ctrl_2__xmod struct{ n string }

func (c flowVal_ctrl_2__xmod) get() string {rt.P("lib/carrier/carrier.go:75:31 flowVal_ctrl_2__xmod.get")
	return c.n
}

func (c flowVal_ctrl_2__xmod) bump(d string) string {rt.P("lib/carrier/carrier.go:79:31 flowVal_ctrl_2__xmod.bump")
	c.n += d
	return c.n
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:84:6 CtxXmodSC")
	c := flowVal_ctrl_2__xmod{n: "c10"}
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
