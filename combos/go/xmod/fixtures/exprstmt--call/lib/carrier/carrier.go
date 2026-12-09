package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_call_effect__xmod_work(p *int, v int) int {rt.P("lib/carrier/carrier.go:7:6 flow_call_effect__xmod_work")
	*p = v
	return v
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXmodE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__xmod_work(&x, a)
	sink(x)
}

func ctrl_1__xmod_work(p *int, v int) int {rt.P("lib/carrier/carrier.go:21:6 ctrl_1__xmod_work")
	*p = v
	return v
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:26:6 CtxXmodC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__xmod_work(&x, a)
	sink(x)
}

func flow_call_effect_string__xmod_work(p *string, v string) string {rt.P("lib/carrier/carrier.go:35:6 flow_call_effect_string__xmod_work")
	*p = v
	return v
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:40:6 CtxXmodSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__xmod_work(&x, a)
	sinkString(x)
}

func ctrl_2__xmod_work(p *string, v string) string {rt.P("lib/carrier/carrier.go:49:6 ctrl_2__xmod_work")
	*p = v
	return v
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:54:6 CtxXmodSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__xmod_work(&x, a)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
