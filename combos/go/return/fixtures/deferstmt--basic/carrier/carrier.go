package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_call__pkg_store(p *int, v int) {rt.P("carrier/carrier.go:7:6 flow_defer_call__pkg_store")
	*p = v
}

func flow_defer_call__pkg_run(p *int, v int) {rt.P("carrier/carrier.go:11:6 flow_defer_call__pkg_run")
	defer flow_defer_call__pkg_store(p, v)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__pkg_run(&x, a)
	return x
}

func ctrl_1__pkg_store(p *int, v int) {rt.P("carrier/carrier.go:24:6 ctrl_1__pkg_store")
	*p = v
}

func ctrl_1__pkg_run(p *int, v int) {rt.P("carrier/carrier.go:28:6 ctrl_1__pkg_run")
	defer ctrl_1__pkg_store(p, v)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:32:6 CtxPkgC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__pkg_run(&x, a)
	return x
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
