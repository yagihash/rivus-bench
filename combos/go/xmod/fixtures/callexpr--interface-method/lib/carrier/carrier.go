package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAdderflow_iface_receiver__xmod interface{ add(n int) int }

type flowImplflow_iface_receiver__xmod struct{ base int }

func (a flowImplflow_iface_receiver__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:11:44 flowImplflow_iface_receiver__xmod.add")
	return a.base + n
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodE")
	var s flowAdderflow_iface_receiver__xmod = flowImplflow_iface_receiver__xmod{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__xmod interface{ add(n int) int }

type flowImplctrl_1__xmod struct{ base int }

func (a flowImplctrl_1__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:28:31 flowImplctrl_1__xmod.add")
	return a.base + n
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:32:6 CtxXmodC")
	var s flowAdderctrl_1__xmod = flowImplctrl_1__xmod{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver_string__xmod interface{ add(n string) string }

type flowImplflow_iface_receiver_string__xmod struct{ base string }

func (a flowImplflow_iface_receiver_string__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:45:51 flowImplflow_iface_receiver_string__xmod.add")
	return a.base + n
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodSE")
	var s flowAdderflow_iface_receiver_string__xmod = flowImplflow_iface_receiver_string__xmod{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderctrl_2__xmod interface{ add(n string) string }

type flowImplctrl_2__xmod struct{ base string }

func (a flowImplctrl_2__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:62:31 flowImplctrl_2__xmod.add")
	return a.base + n
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:66:6 CtxXmodSC")
	var s flowAdderctrl_2__xmod = flowImplctrl_2__xmod{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
