package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_param_call__xmod_apply(f func(int) int, n int) int {rt.P("lib/carrier/carrier.go:7:6 flow_param_call__xmod_apply")
	return f(n)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:11:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("lib/carrier/carrier.go:15:7 func-lit")
		return n
	}
	r := flow_param_call__xmod_apply(f, x)
	sink(r)
}

func ctrl_1__xmod_apply(f func(int) int, n int) int {rt.P("lib/carrier/carrier.go:22:6 ctrl_1__xmod_apply")
	return f(n)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:26:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("lib/carrier/carrier.go:30:7 func-lit")
		return n
	}
	r := ctrl_1__xmod_apply(f, x)
	sink(r)
}

func flow_param_call_string__xmod_apply(f func(string) string, n string) string {rt.P("lib/carrier/carrier.go:37:6 flow_param_call_string__xmod_apply")
	return f(n)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:41:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("lib/carrier/carrier.go:45:7 func-lit")
		return n
	}
	r := flow_param_call_string__xmod_apply(f, x)
	sinkString(r)
}

func ctrl_2__xmod_apply(f func(string) string, n string) string {rt.P("lib/carrier/carrier.go:52:6 ctrl_2__xmod_apply")
	return f(n)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:56:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("lib/carrier/carrier.go:60:7 func-lit")
		return n
	}
	r := ctrl_2__xmod_apply(f, x)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
