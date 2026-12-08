package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_args_at_statement__pkg_store(p *int, v int) {rt.P("carrier/carrier.go:7:6 flow_defer_args_at_statement__pkg_store")
	*p = v
}

func flow_defer_args_at_statement__pkg_args(p *int, x, y int) {rt.P("carrier/carrier.go:11:6 flow_defer_args_at_statement__pkg_args")
	defer flow_defer_args_at_statement__pkg_store(p, x)
	x = y
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:16:6 CtxPkgE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__pkg_args(&x, a, b)
	return x
}

func ctrl_1__pkg_store(p *int, v int) {rt.P("carrier/carrier.go:24:6 ctrl_1__pkg_store")
	*p = v
}

func ctrl_1__pkg_args(p *int, x, y int) {rt.P("carrier/carrier.go:28:6 ctrl_1__pkg_args")
	defer ctrl_1__pkg_store(p, x)
	x = y
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:33:6 CtxPkgC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__pkg_args(&x, a, b)
	return x
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
