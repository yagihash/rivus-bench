package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_tuple_second__pkg_pair(p, q int) (int, int) {rt.P("carrier/carrier.go:7:6 flow_tuple_second__pkg_pair")
	return q, p
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:11:6 CtxPkgE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__pkg_pair(p, q)
	_ = b
	return a
}

func ctrl_1__pkg_pair(p, q int) (int, int) {rt.P("carrier/carrier.go:21:6 ctrl_1__pkg_pair")
	return q, p
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:25:6 CtxPkgC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__pkg_pair(p, q)
	_ = b
	return a
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
