package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_result__xmod_named(a int) (r int) {rt.P("lib/carrier/carrier.go:7:6 flow_defer_result__xmod_named")
	defer func() {rt.P("lib/carrier/carrier.go:8:8 func-lit")
		r += a
	}()
	return 0
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__xmod_named(a)
	sink(r)
}

func ctrl_1__xmod_named(a int) (r int) {rt.P("lib/carrier/carrier.go:22:6 ctrl_1__xmod_named")
	defer func() {rt.P("lib/carrier/carrier.go:23:8 func-lit")
		r += a
	}()
	return 0
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__xmod_named(a)
	sink(r)
}

func flow_defer_result_string__xmod_named(a string) (r string) {rt.P("lib/carrier/carrier.go:37:6 flow_defer_result_string__xmod_named")
	defer func() {rt.P("lib/carrier/carrier.go:38:8 func-lit")
		r += a
	}()
	return ""
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:44:6 CtxXmodSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__xmod_named(a)
	sinkString(r)
}

func ctrl_2__xmod_named(a string) (r string) {rt.P("lib/carrier/carrier.go:52:6 ctrl_2__xmod_named")
	defer func() {rt.P("lib/carrier/carrier.go:53:8 func-lit")
		r += a
	}()
	return ""
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:59:6 CtxXmodSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__xmod_named(a)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
