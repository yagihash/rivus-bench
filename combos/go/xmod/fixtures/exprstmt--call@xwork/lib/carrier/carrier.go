package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_call_effect__xwork_work(p *int, v int) int {rt.P("lib/carrier/carrier.go:7:6 flow_call_effect__xwork_work")
	*p = v
	return v
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:12:6 CtxXworkE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__xwork_work(&x, a)
	sink(x)
}

func flow_call_effect_string__xwork_work(p *string, v string) string {rt.P("lib/carrier/carrier.go:21:6 flow_call_effect_string__xwork_work")
	*p = v
	return v
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:26:6 CtxXworkSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__xwork_work(&x, a)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
