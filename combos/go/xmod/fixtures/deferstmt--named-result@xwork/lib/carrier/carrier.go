package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_result__xwork_named(a int) (r int) {rt.P("lib/carrier/carrier.go:7:6 flow_defer_result__xwork_named")
	defer func() {rt.P("lib/carrier/carrier.go:8:8 func-lit")
		r += a
	}()
	return 0
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXworkE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__xwork_named(a)
	sink(r)
}

func flow_defer_result_string__xwork_named(a string) (r string) {rt.P("lib/carrier/carrier.go:22:6 flow_defer_result_string__xwork_named")
	defer func() {rt.P("lib/carrier/carrier.go:23:8 func-lit")
		r += a
	}()
	return ""
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:29:6 CtxXworkSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__xwork_named(a)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
