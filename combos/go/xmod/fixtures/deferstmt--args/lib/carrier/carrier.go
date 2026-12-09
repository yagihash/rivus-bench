package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_args_at_statement__xmod_store(p *int, v int) {rt.P("lib/carrier/carrier.go:7:6 flow_defer_args_at_statement__xmod_store")
	*p = v
}

func flow_defer_args_at_statement__xmod_args(p *int, x, y int) {rt.P("lib/carrier/carrier.go:11:6 flow_defer_args_at_statement__xmod_args")
	defer flow_defer_args_at_statement__xmod_store(p, x)
	x = y
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:16:6 CtxXmodE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__xmod_args(&x, a, b)
	sink(x)
}

func ctrl_1__xmod_store(p *int, v int) {rt.P("lib/carrier/carrier.go:24:6 ctrl_1__xmod_store")
	*p = v
}

func ctrl_1__xmod_args(p *int, x, y int) {rt.P("lib/carrier/carrier.go:28:6 ctrl_1__xmod_args")
	defer ctrl_1__xmod_store(p, x)
	x = y
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:33:6 CtxXmodC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__xmod_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement_string__xmod_store(p *string, v string) {rt.P("lib/carrier/carrier.go:41:6 flow_defer_args_at_statement_string__xmod_store")
	*p = v
}

func flow_defer_args_at_statement_string__xmod_args(p *string, x, y string) {rt.P("lib/carrier/carrier.go:45:6 flow_defer_args_at_statement_string__xmod_args")
	defer flow_defer_args_at_statement_string__xmod_store(p, x)
	x = y
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:50:6 CtxXmodSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_args_at_statement_string__xmod_args(&x, a, b)
	sinkString(x)
}

func ctrl_2__xmod_store(p *string, v string) {rt.P("lib/carrier/carrier.go:58:6 ctrl_2__xmod_store")
	*p = v
}

func ctrl_2__xmod_args(p *string, x, y string) {rt.P("lib/carrier/carrier.go:62:6 ctrl_2__xmod_args")
	defer ctrl_2__xmod_store(p, x)
	x = y
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:67:6 CtxXmodSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__xmod_args(&x, a, b)
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
