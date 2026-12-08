package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_tuple_second__pkg_pair(p, q int) (int, int) {rt.P("carrier/carrier.go:7:6 flow_tuple_second__pkg_pair")
	return q, p
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__pkg_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__pkg_pair(p, q int) (int, int) {rt.P("carrier/carrier.go:21:6 ctrl_1__pkg_pair")
	return q, p
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:25:6 CtxPkgC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__pkg_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second_string__pkg_pair(p, q string) (string, string) {rt.P("carrier/carrier.go:35:6 flow_tuple_second_string__pkg_pair")
	return q, p
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:39:6 CtxPkgSE")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__pkg_pair(p, q)
	_ = b
	sinkString(a)
}

func ctrl_2__pkg_pair(p, q string) (string, string) {rt.P("carrier/carrier.go:49:6 ctrl_2__pkg_pair")
	return q, p
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:53:6 CtxPkgSC")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__pkg_pair(p, q)
	_ = b
	sinkString(a)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
