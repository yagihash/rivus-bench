package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAdderflow_iface_receiver__pkg interface{ add(n int) int }

type flowImplflow_iface_receiver__pkg struct{ base int }

func (a flowImplflow_iface_receiver__pkg) add(n int) int {rt.P("carrier/carrier.go:11:43 flowImplflow_iface_receiver__pkg.add")
	return a.base + n
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	var s flowAdderflow_iface_receiver__pkg = flowImplflow_iface_receiver__pkg{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__pkg interface{ add(n int) int }

type flowImplctrl_1__pkg struct{ base int }

func (a flowImplctrl_1__pkg) add(n int) int {rt.P("carrier/carrier.go:28:30 flowImplctrl_1__pkg.add")
	return a.base + n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:32:6 CtxPkgC")
	var s flowAdderctrl_1__pkg = flowImplctrl_1__pkg{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver_string__pkg interface{ add(n string) string }

type flowImplflow_iface_receiver_string__pkg struct{ base string }

func (a flowImplflow_iface_receiver_string__pkg) add(n string) string {rt.P("carrier/carrier.go:45:50 flowImplflow_iface_receiver_string__pkg.add")
	return a.base + n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:49:6 CtxPkgSE")
	var s flowAdderflow_iface_receiver_string__pkg = flowImplflow_iface_receiver_string__pkg{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderctrl_2__pkg interface{ add(n string) string }

type flowImplctrl_2__pkg struct{ base string }

func (a flowImplctrl_2__pkg) add(n string) string {rt.P("carrier/carrier.go:62:30 flowImplctrl_2__pkg.add")
	return a.base + n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:66:6 CtxPkgSC")
	var s flowAdderctrl_2__pkg = flowImplctrl_2__pkg{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
