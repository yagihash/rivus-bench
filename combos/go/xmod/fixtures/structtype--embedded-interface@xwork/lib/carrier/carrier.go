package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_embedded_receiver__xwork_get interface{ get() int }

type flow_embedded_receiver__xwork_impl struct{ n int }

func (x flow_embedded_receiver__xwork_impl) get() int {rt.P("lib/carrier/carrier.go:11:45 flow_embedded_receiver__xwork_impl.get")
	return x.n
}

type flow_embedded_receiver__xwork_holder struct{ flow_embedded_receiver__xwork_get }

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__xwork_holder{flow_embedded_receiver__xwork_get: flow_embedded_receiver__xwork_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver_string__xwork_get interface{ get() string }

type flow_embedded_receiver_string__xwork_impl struct{ n string }

func (x flow_embedded_receiver_string__xwork_impl) get() string {rt.P("lib/carrier/carrier.go:30:52 flow_embedded_receiver_string__xwork_impl.get")
	return x.n
}

type flow_embedded_receiver_string__xwork_holder struct{ flow_embedded_receiver_string__xwork_get }

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:36:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__xwork_holder{flow_embedded_receiver_string__xwork_get: flow_embedded_receiver_string__xwork_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
