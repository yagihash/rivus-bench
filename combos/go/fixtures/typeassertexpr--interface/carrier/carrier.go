package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowGetter_flow_assert_interface__pkg interface{ get() int }

type flowG_flow_assert_interface__pkg struct{ n int }

func (g flowG_flow_assert_interface__pkg) get() int {rt.P("carrier/carrier.go:11:43 flowG_flow_assert_interface__pkg.get")
	return g.n
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__pkg{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__pkg)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_ctrl_1__pkg interface{ get() int }

type flowG_ctrl_1__pkg struct{ n int }

func (g flowG_ctrl_1__pkg) get() int {rt.P("carrier/carrier.go:32:28 flowG_ctrl_1__pkg.get")
	return g.n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:36:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__pkg{n: x}
	s, ok := i.(flowGetter_ctrl_1__pkg)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_flow_assert_interface_string__pkg interface{ get() string }

type flowG_flow_assert_interface_string__pkg struct{ n string }

func (g flowG_flow_assert_interface_string__pkg) get() string {rt.P("carrier/carrier.go:53:50 flowG_flow_assert_interface_string__pkg.get")
	return g.n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:57:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__pkg{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__pkg)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_ctrl_2__pkg interface{ get() string }

type flowG_ctrl_2__pkg struct{ n string }

func (g flowG_ctrl_2__pkg) get() string {rt.P("carrier/carrier.go:74:28 flowG_ctrl_2__pkg.get")
	return g.n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:78:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__pkg{n: x}
	s, ok := i.(flowGetter_ctrl_2__pkg)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
