package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_lifo__pkg_store(p *int, v int) {rt.P("carrier/carrier.go:7:6 flow_defer_lifo__pkg_store")
	*p = v
}

func flow_defer_lifo__pkg_loop(p *int, xs [2]int) {rt.P("carrier/carrier.go:11:6 flow_defer_lifo__pkg_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__pkg_store(p, xs[i])
	}
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:17:6 CtxPkgE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__pkg_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__pkg_store(p *int, v int) {rt.P("carrier/carrier.go:25:6 ctrl_1__pkg_store")
	*p = v
}

func ctrl_1__pkg_loop(p *int, xs [2]int) {rt.P("carrier/carrier.go:29:6 ctrl_1__pkg_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__pkg_store(p, xs[i])
	}
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:35:6 CtxPkgC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__pkg_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo_string__pkg_store(p *string, v string) {rt.P("carrier/carrier.go:43:6 flow_defer_lifo_string__pkg_store")
	*p = v
}

func flow_defer_lifo_string__pkg_loop(p *string, xs [2]string) {rt.P("carrier/carrier.go:47:6 flow_defer_lifo_string__pkg_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__pkg_store(p, xs[i])
	}
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:53:6 CtxPkgSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__pkg_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__pkg_store(p *string, v string) {rt.P("carrier/carrier.go:61:6 ctrl_2__pkg_store")
	*p = v
}

func ctrl_2__pkg_loop(p *string, xs [2]string) {rt.P("carrier/carrier.go:65:6 ctrl_2__pkg_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__pkg_store(p, xs[i])
	}
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:71:6 CtxPkgSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__pkg_loop(&x, [2]string{a, b})
	sinkString(x)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
