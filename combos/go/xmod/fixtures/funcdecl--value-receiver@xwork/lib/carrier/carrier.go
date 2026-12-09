package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowVal_flow_receiver_copy__xwork struct{ n int }

func (c flowVal_flow_receiver_copy__xwork) get() int {rt.P("lib/carrier/carrier.go:9:44 flowVal_flow_receiver_copy__xwork.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__xwork) bump(d int) int {rt.P("lib/carrier/carrier.go:13:44 flowVal_flow_receiver_copy__xwork.bump")
	c.n += d
	return c.n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:18:6 CtxXworkE")
	c := flowVal_flow_receiver_copy__xwork{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy_string__xwork struct{ n string }

func (c flowVal_flow_receiver_copy_string__xwork) get() string {rt.P("lib/carrier/carrier.go:31:51 flowVal_flow_receiver_copy_string__xwork.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__xwork) bump(d string) string {rt.P("lib/carrier/carrier.go:35:51 flowVal_flow_receiver_copy_string__xwork.bump")
	c.n += d
	return c.n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXworkSE")
	c := flowVal_flow_receiver_copy_string__xwork{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
