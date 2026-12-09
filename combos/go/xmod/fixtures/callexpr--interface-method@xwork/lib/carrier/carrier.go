package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAdderflow_iface_receiver__xwork interface{ add(n int) int }

type flowImplflow_iface_receiver__xwork struct{ base int }

func (a flowImplflow_iface_receiver__xwork) add(n int) int {rt.P("lib/carrier/carrier.go:11:45 flowImplflow_iface_receiver__xwork.add")
	return a.base + n
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXworkE")
	var s flowAdderflow_iface_receiver__xwork = flowImplflow_iface_receiver__xwork{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver_string__xwork interface{ add(n string) string }

type flowImplflow_iface_receiver_string__xwork struct{ base string }

func (a flowImplflow_iface_receiver_string__xwork) add(n string) string {rt.P("lib/carrier/carrier.go:28:52 flowImplflow_iface_receiver_string__xwork.add")
	return a.base + n
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:32:6 CtxXworkSE")
	var s flowAdderflow_iface_receiver_string__xwork = flowImplflow_iface_receiver_string__xwork{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
