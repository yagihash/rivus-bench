package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_embedded_receiver__pkg_get interface{ get() int }

type flow_embedded_receiver__pkg_impl struct{ n int }

func (x flow_embedded_receiver__pkg_impl) get() int {rt.P("carrier/carrier.go:11:43 flow_embedded_receiver__pkg_impl.get")
	return x.n
}

type flow_embedded_receiver__pkg_holder struct{ flow_embedded_receiver__pkg_get }

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:17:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__pkg_holder{flow_embedded_receiver__pkg_get: flow_embedded_receiver__pkg_impl{n: x}}
	r := h.get()
	sink(r)
}

type ctrl_1__pkg_get interface{ get() int }

type ctrl_1__pkg_impl struct{ n int }

func (x ctrl_1__pkg_impl) get() int {rt.P("carrier/carrier.go:30:27 ctrl_1__pkg_impl.get")
	return x.n
}

type ctrl_1__pkg_holder struct{ ctrl_1__pkg_get }

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__pkg_holder{ctrl_1__pkg_get: ctrl_1__pkg_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver_string__pkg_get interface{ get() string }

type flow_embedded_receiver_string__pkg_impl struct{ n string }

func (x flow_embedded_receiver_string__pkg_impl) get() string {rt.P("carrier/carrier.go:49:50 flow_embedded_receiver_string__pkg_impl.get")
	return x.n
}

type flow_embedded_receiver_string__pkg_holder struct{ flow_embedded_receiver_string__pkg_get }

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:55:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__pkg_holder{flow_embedded_receiver_string__pkg_get: flow_embedded_receiver_string__pkg_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type ctrl_2__pkg_get interface{ get() string }

type ctrl_2__pkg_impl struct{ n string }

func (x ctrl_2__pkg_impl) get() string {rt.P("carrier/carrier.go:68:27 ctrl_2__pkg_impl.get")
	return x.n
}

type ctrl_2__pkg_holder struct{ ctrl_2__pkg_get }

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:74:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__pkg_holder{ctrl_2__pkg_get: ctrl_2__pkg_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
