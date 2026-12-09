package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_holder_receiver__xwork_get interface{ get() int }

type flow_holder_receiver__xwork_impl struct{ n int }

func (x flow_holder_receiver__xwork_impl) get() int {rt.P("lib/carrier/carrier.go:11:43 flow_holder_receiver__xwork_impl.get")
	return x.n
}

type flow_holder_receiver__xwork_holder struct{ g flow_holder_receiver__xwork_get }

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__xwork_holder{g: flow_holder_receiver__xwork_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type flow_holder_receiver_string__xwork_get interface{ get() string }

type flow_holder_receiver_string__xwork_impl struct{ n string }

func (x flow_holder_receiver_string__xwork_impl) get() string {rt.P("lib/carrier/carrier.go:30:50 flow_holder_receiver_string__xwork_impl.get")
	return x.n
}

type flow_holder_receiver_string__xwork_holder struct{ g flow_holder_receiver_string__xwork_get }

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:36:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_holder_receiver_string__xwork_holder{g: flow_holder_receiver_string__xwork_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
