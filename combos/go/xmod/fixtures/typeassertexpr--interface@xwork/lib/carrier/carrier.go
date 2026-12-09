package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowGetter_flow_assert_interface__xwork interface{ get() int }

type flowG_flow_assert_interface__xwork struct{ n int }

func (g flowG_flow_assert_interface__xwork) get() int {rt.P("lib/carrier/carrier.go:11:45 flowG_flow_assert_interface__xwork.get")
	return g.n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__xwork{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__xwork)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_flow_assert_interface_string__xwork interface{ get() string }

type flowG_flow_assert_interface_string__xwork struct{ n string }

func (g flowG_flow_assert_interface_string__xwork) get() string {rt.P("lib/carrier/carrier.go:32:52 flowG_flow_assert_interface_string__xwork.get")
	return g.n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:36:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__xwork{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__xwork)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
