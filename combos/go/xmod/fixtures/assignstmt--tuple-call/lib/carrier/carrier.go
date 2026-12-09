package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_tuple_second__xmod_pair(p, q int) (int, int) {rt.P("lib/carrier/carrier.go:7:6 flow_tuple_second__xmod_pair")
	return q, p
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXmodE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__xmod_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__xmod_pair(p, q int) (int, int) {rt.P("lib/carrier/carrier.go:21:6 ctrl_1__xmod_pair")
	return q, p
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:25:6 CtxXmodC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__xmod_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second_string__xmod_pair(p, q string) (string, string) {rt.P("lib/carrier/carrier.go:35:6 flow_tuple_second_string__xmod_pair")
	return q, p
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:39:6 CtxXmodSE")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__xmod_pair(p, q)
	_ = b
	sinkString(a)
}

func ctrl_2__xmod_pair(p, q string) (string, string) {rt.P("lib/carrier/carrier.go:49:6 ctrl_2__xmod_pair")
	return q, p
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:53:6 CtxXmodSC")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__xmod_pair(p, q)
	_ = b
	sinkString(a)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
