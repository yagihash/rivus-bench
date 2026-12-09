package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_tuple_second__xwork_pair(p, q int) (int, int) {rt.P("lib/carrier/carrier.go:7:6 flow_tuple_second__xwork_pair")
	return q, p
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXworkE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__xwork_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second_string__xwork_pair(p, q string) (string, string) {rt.P("lib/carrier/carrier.go:21:6 flow_tuple_second_string__xwork_pair")
	return q, p
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:25:6 CtxXworkSE")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__xwork_pair(p, q)
	_ = b
	sinkString(a)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
