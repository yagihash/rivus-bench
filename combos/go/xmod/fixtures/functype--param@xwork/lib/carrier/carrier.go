package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_param_call__xwork_apply(f func(int) int, n int) int {rt.P("lib/carrier/carrier.go:7:6 flow_param_call__xwork_apply")
	return f(n)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("lib/carrier/carrier.go:15:7 func-lit")
		return n
	}
	r := flow_param_call__xwork_apply(f, x)
	sink(r)
}

func flow_param_call_string__xwork_apply(f func(string) string, n string) string {rt.P("lib/carrier/carrier.go:22:6 flow_param_call_string__xwork_apply")
	return f(n)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:26:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("lib/carrier/carrier.go:30:7 func-lit")
		return n
	}
	r := flow_param_call_string__xwork_apply(f, x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
