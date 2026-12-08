package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_dynamic_first__pkg_get interface{ get() int }

type flow_dynamic_first__pkg_x struct{ n int }

func (x flow_dynamic_first__pkg_x) get() int {rt.P("carrier/carrier.go:11:36 flow_dynamic_first__pkg_x.get")
	return x.n
}

type flow_dynamic_first__pkg_y struct{ n int }

func (y flow_dynamic_first__pkg_y) get() int {rt.P("carrier/carrier.go:17:36 flow_dynamic_first__pkg_y.get")
	return y.n + -5
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:21:6 CtxPkgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__pkg_get = flow_dynamic_first__pkg_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__pkg_y{n: y}
	}
	r := i.get()
	return r
}

type ctrl_1__pkg_get interface{ get() int }

type ctrl_1__pkg_x struct{ n int }

func (x ctrl_1__pkg_x) get() int {rt.P("carrier/carrier.go:38:24 ctrl_1__pkg_x.get")
	return x.n
}

type ctrl_1__pkg_y struct{ n int }

func (y ctrl_1__pkg_y) get() int {rt.P("carrier/carrier.go:44:24 ctrl_1__pkg_y.get")
	return y.n + -5
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:48:6 CtxPkgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__pkg_get = ctrl_1__pkg_x{n: x}
	if rt.D() {
		i = ctrl_1__pkg_y{n: y}
	}
	r := i.get()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
