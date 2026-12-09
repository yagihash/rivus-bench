package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_lifo__xwork_store(p *int, v int) {rt.P("lib/carrier/carrier.go:7:6 flow_defer_lifo__xwork_store")
	*p = v
}

func flow_defer_lifo__xwork_loop(p *int, xs [2]int) {rt.P("lib/carrier/carrier.go:11:6 flow_defer_lifo__xwork_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__xwork_store(p, xs[i])
	}
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXworkE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__xwork_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo_string__xwork_store(p *string, v string) {rt.P("lib/carrier/carrier.go:25:6 flow_defer_lifo_string__xwork_store")
	*p = v
}

func flow_defer_lifo_string__xwork_loop(p *string, xs [2]string) {rt.P("lib/carrier/carrier.go:29:6 flow_defer_lifo_string__xwork_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__xwork_store(p, xs[i])
	}
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:35:6 CtxXworkSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__xwork_loop(&x, [2]string{a, b})
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
