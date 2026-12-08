package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_holder_receiver__pkg_get interface{ get() int }

type flow_holder_receiver__pkg_impl struct{ n int }

func (x flow_holder_receiver__pkg_impl) get() int {rt.P("carrier/carrier.go:11:41 flow_holder_receiver__pkg_impl.get")
	return x.n
}

type flow_holder_receiver__pkg_holder struct{ g flow_holder_receiver__pkg_get }

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:17:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__pkg_holder{g: flow_holder_receiver__pkg_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type ctrl_1__pkg_get interface{ get() int }

type ctrl_1__pkg_impl struct{ n int }

func (x ctrl_1__pkg_impl) get() int {rt.P("carrier/carrier.go:30:27 ctrl_1__pkg_impl.get")
	return x.n
}

type ctrl_1__pkg_holder struct{ g ctrl_1__pkg_get }

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__pkg_holder{g: ctrl_1__pkg_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type flow_holder_receiver_string__pkg_get interface{ get() string }

type flow_holder_receiver_string__pkg_impl struct{ n string }

func (x flow_holder_receiver_string__pkg_impl) get() string {rt.P("carrier/carrier.go:49:48 flow_holder_receiver_string__pkg_impl.get")
	return x.n
}

type flow_holder_receiver_string__pkg_holder struct{ g flow_holder_receiver_string__pkg_get }

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:55:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_holder_receiver_string__pkg_holder{g: flow_holder_receiver_string__pkg_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

type ctrl_2__pkg_get interface{ get() string }

type ctrl_2__pkg_impl struct{ n string }

func (x ctrl_2__pkg_impl) get() string {rt.P("carrier/carrier.go:68:27 ctrl_2__pkg_impl.get")
	return x.n
}

type ctrl_2__pkg_holder struct{ g ctrl_2__pkg_get }

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:74:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__pkg_holder{g: ctrl_2__pkg_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
