package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_call__xmod_store(p *int, v int) {rt.P("lib/carrier/carrier.go:7:6 flow_defer_call__xmod_store")
	*p = v
}

func flow_defer_call__xmod_run(p *int, v int) {rt.P("lib/carrier/carrier.go:11:6 flow_defer_call__xmod_run")
	defer flow_defer_call__xmod_store(p, v)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXmodE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__xmod_run(&x, a)
	sink(x)
}

func ctrl_1__xmod_store(p *int, v int) {rt.P("lib/carrier/carrier.go:24:6 ctrl_1__xmod_store")
	*p = v
}

func ctrl_1__xmod_run(p *int, v int) {rt.P("lib/carrier/carrier.go:28:6 ctrl_1__xmod_run")
	defer ctrl_1__xmod_store(p, v)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:32:6 CtxXmodC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__xmod_run(&x, a)
	sink(x)
}

func flow_defer_call_string__xmod_store(p *string, v string) {rt.P("lib/carrier/carrier.go:41:6 flow_defer_call_string__xmod_store")
	*p = v
}

func flow_defer_call_string__xmod_run(p *string, v string) {rt.P("lib/carrier/carrier.go:45:6 flow_defer_call_string__xmod_run")
	defer flow_defer_call_string__xmod_store(p, v)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:49:6 CtxXmodSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_defer_call_string__xmod_run(&x, a)
	sinkString(x)
}

func ctrl_2__xmod_store(p *string, v string) {rt.P("lib/carrier/carrier.go:58:6 ctrl_2__xmod_store")
	*p = v
}

func ctrl_2__xmod_run(p *string, v string) {rt.P("lib/carrier/carrier.go:62:6 ctrl_2__xmod_run")
	defer ctrl_2__xmod_store(p, v)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:66:6 CtxXmodSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__xmod_run(&x, a)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
