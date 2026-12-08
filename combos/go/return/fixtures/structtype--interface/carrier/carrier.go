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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:17:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__pkg_holder{g: flow_holder_receiver__pkg_impl{n: x}}
	r := h.g.get()
	return r
}

type ctrl_1__pkg_get interface{ get() int }

type ctrl_1__pkg_impl struct{ n int }

func (x ctrl_1__pkg_impl) get() int {rt.P("carrier/carrier.go:30:27 ctrl_1__pkg_impl.get")
	return x.n
}

type ctrl_1__pkg_holder struct{ g ctrl_1__pkg_get }

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__pkg_holder{g: ctrl_1__pkg_impl{n: x}}
	r := h.g.get()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
