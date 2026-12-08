package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowGetter_flow_assert_interface__pkg interface{ get() int }

type flowG_flow_assert_interface__pkg struct{ n int }

func (g flowG_flow_assert_interface__pkg) get() int {rt.P("carrier/carrier.go:11:43 flowG_flow_assert_interface__pkg.get")
	return g.n
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__pkg{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__pkg)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type flowGetter_ctrl_1__pkg interface{ get() int }

type flowG_ctrl_1__pkg struct{ n int }

func (g flowG_ctrl_1__pkg) get() int {rt.P("carrier/carrier.go:32:28 flowG_ctrl_1__pkg.get")
	return g.n
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__pkg{n: x}
	s, ok := i.(flowGetter_ctrl_1__pkg)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
