package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_call__xwork_store(p *int, v int) {rt.P("lib/carrier/carrier.go:7:6 flow_defer_call__xwork_store")
	*p = v
}

func flow_defer_call__xwork_run(p *int, v int) {rt.P("lib/carrier/carrier.go:11:6 flow_defer_call__xwork_run")
	defer flow_defer_call__xwork_store(p, v)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXworkE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__xwork_run(&x, a)
	sink(x)
}

func flow_defer_call_string__xwork_store(p *string, v string) {rt.P("lib/carrier/carrier.go:24:6 flow_defer_call_string__xwork_store")
	*p = v
}

func flow_defer_call_string__xwork_run(p *string, v string) {rt.P("lib/carrier/carrier.go:28:6 flow_defer_call_string__xwork_run")
	defer flow_defer_call_string__xwork_store(p, v)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:32:6 CtxXworkSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__xwork_run(&x, a)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
