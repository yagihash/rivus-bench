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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:17:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__pkg_holder{flow_embedded_receiver__pkg_get: flow_embedded_receiver__pkg_impl{n: x}}
	r := h.get()
	return r
}

type ctrl_1__pkg_get interface{ get() int }

type ctrl_1__pkg_impl struct{ n int }

func (x ctrl_1__pkg_impl) get() int {rt.P("carrier/carrier.go:30:27 ctrl_1__pkg_impl.get")
	return x.n
}

type ctrl_1__pkg_holder struct{ ctrl_1__pkg_get }

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__pkg_holder{ctrl_1__pkg_get: ctrl_1__pkg_impl{n: x}}
	r := h.get()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
