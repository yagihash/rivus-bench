package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAdderflow_iface_receiver__pkg interface{ add(n int) int }

type flowImplflow_iface_receiver__pkg struct{ base int }

func (a flowImplflow_iface_receiver__pkg) add(n int) int {rt.P("carrier/carrier.go:11:43 flowImplflow_iface_receiver__pkg.add")
	return a.base + n
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	var s flowAdderflow_iface_receiver__pkg = flowImplflow_iface_receiver__pkg{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

type flowAdderctrl_1__pkg interface{ add(n int) int }

type flowImplctrl_1__pkg struct{ base int }

func (a flowImplctrl_1__pkg) add(n int) int {rt.P("carrier/carrier.go:28:30 flowImplctrl_1__pkg.add")
	return a.base + n
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:32:6 CtxPkgC")
	var s flowAdderctrl_1__pkg = flowImplctrl_1__pkg{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
