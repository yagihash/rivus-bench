package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_holder_receiver__xmod_get interface{ get() int }

type flow_holder_receiver__xmod_impl struct{ n int }

func (x flow_holder_receiver__xmod_impl) get() int {rt.P("lib/carrier/carrier.go:11:42 flow_holder_receiver__xmod_impl.get")
	return x.n
}

type flow_holder_receiver__xmod_holder struct{ g flow_holder_receiver__xmod_get }

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__xmod_holder{g: flow_holder_receiver__xmod_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type ctrl_1__xmod_get interface{ get() int }

type ctrl_1__xmod_impl struct{ n int }

func (x ctrl_1__xmod_impl) get() int {rt.P("lib/carrier/carrier.go:30:28 ctrl_1__xmod_impl.get")
	return x.n
}

type ctrl_1__xmod_holder struct{ g ctrl_1__xmod_get }

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:36:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__xmod_holder{g: ctrl_1__xmod_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type flow_holder_receiver_string__xmod_get interface{ get() string }

type flow_holder_receiver_string__xmod_impl struct{ n string }

func (x flow_holder_receiver_string__xmod_impl) get() string {rt.P("lib/carrier/carrier.go:49:49 flow_holder_receiver_string__xmod_impl.get")
	return x.n
}

type flow_holder_receiver_string__xmod_holder struct{ g flow_holder_receiver_string__xmod_get }

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:55:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_holder_receiver_string__xmod_holder{g: flow_holder_receiver_string__xmod_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

type ctrl_2__xmod_get interface{ get() string }

type ctrl_2__xmod_impl struct{ n string }

func (x ctrl_2__xmod_impl) get() string {rt.P("lib/carrier/carrier.go:68:28 ctrl_2__xmod_impl.get")
	return x.n
}

type ctrl_2__xmod_holder struct{ g ctrl_2__xmod_get }

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:74:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__xmod_holder{g: ctrl_2__xmod_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
