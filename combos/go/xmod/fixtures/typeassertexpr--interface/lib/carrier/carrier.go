package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowGetter_flow_assert_interface__xmod interface{ get() int }

type flowG_flow_assert_interface__xmod struct{ n int }

func (g flowG_flow_assert_interface__xmod) get() int {rt.P("lib/carrier/carrier.go:11:44 flowG_flow_assert_interface__xmod.get")
	return g.n
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__xmod{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__xmod)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_ctrl_1__xmod interface{ get() int }

type flowG_ctrl_1__xmod struct{ n int }

func (g flowG_ctrl_1__xmod) get() int {rt.P("lib/carrier/carrier.go:32:29 flowG_ctrl_1__xmod.get")
	return g.n
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:36:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__xmod{n: x}
	s, ok := i.(flowGetter_ctrl_1__xmod)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_flow_assert_interface_string__xmod interface{ get() string }

type flowG_flow_assert_interface_string__xmod struct{ n string }

func (g flowG_flow_assert_interface_string__xmod) get() string {rt.P("lib/carrier/carrier.go:53:51 flowG_flow_assert_interface_string__xmod.get")
	return g.n
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:57:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__xmod{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__xmod)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_ctrl_2__xmod interface{ get() string }

type flowG_ctrl_2__xmod struct{ n string }

func (g flowG_ctrl_2__xmod) get() string {rt.P("lib/carrier/carrier.go:74:29 flowG_ctrl_2__xmod.get")
	return g.n
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:78:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__xmod{n: x}
	s, ok := i.(flowGetter_ctrl_2__xmod)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
