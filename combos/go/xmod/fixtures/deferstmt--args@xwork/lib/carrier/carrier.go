package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_args_at_statement__xwork_store(p *int, v int) {rt.P("lib/carrier/carrier.go:7:6 flow_defer_args_at_statement__xwork_store")
	*p = v
}

func flow_defer_args_at_statement__xwork_args(p *int, x, y int) {rt.P("lib/carrier/carrier.go:11:6 flow_defer_args_at_statement__xwork_args")
	defer flow_defer_args_at_statement__xwork_store(p, x)
	x = y
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXworkE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__xwork_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement_string__xwork_store(p *string, v string) {rt.P("lib/carrier/carrier.go:24:6 flow_defer_args_at_statement_string__xwork_store")
	*p = v
}

func flow_defer_args_at_statement_string__xwork_args(p *string, x, y string) {rt.P("lib/carrier/carrier.go:28:6 flow_defer_args_at_statement_string__xwork_args")
	defer flow_defer_args_at_statement_string__xwork_store(p, x)
	x = y
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:33:6 CtxXworkSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_args_at_statement_string__xwork_args(&x, a, b)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
