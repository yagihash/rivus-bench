package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_call_effect__pkg_work(p *int, v int) int {rt.P("carrier/carrier.go:7:6 flow_call_effect__pkg_work")
	*p = v
	return v
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:12:6 CtxPkgE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__pkg_work(&x, a)
	return x
}

func ctrl_1__pkg_work(p *int, v int) int {rt.P("carrier/carrier.go:21:6 ctrl_1__pkg_work")
	*p = v
	return v
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:26:6 CtxPkgC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__pkg_work(&x, a)
	return x
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
