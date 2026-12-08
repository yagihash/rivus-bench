package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_call_effect__pkg_work(p *int, v int) int {rt.P("carrier/carrier.go:7:6 flow_call_effect__pkg_work")
	*p = v
	return v
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:12:6 CtxPkgE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__pkg_work(&x, a)
	sink(x)
}

func ctrl_1__pkg_work(p *int, v int) int {rt.P("carrier/carrier.go:21:6 ctrl_1__pkg_work")
	*p = v
	return v
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:26:6 CtxPkgC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__pkg_work(&x, a)
	sink(x)
}

func flow_call_effect_string__pkg_work(p *string, v string) string {rt.P("carrier/carrier.go:35:6 flow_call_effect_string__pkg_work")
	*p = v
	return v
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:40:6 CtxPkgSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__pkg_work(&x, a)
	sinkString(x)
}

func ctrl_2__pkg_work(p *string, v string) string {rt.P("carrier/carrier.go:49:6 ctrl_2__pkg_work")
	*p = v
	return v
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:54:6 CtxPkgSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__pkg_work(&x, a)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
