package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_defer_result__pkg_named(a int) (r int) {rt.P("carrier/carrier.go:7:6 flow_defer_result__pkg_named")
	defer func() {rt.P("carrier/carrier.go:8:8 func-lit")
		r += a
	}()
	return 0
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__pkg_named(a)
	sink(r)
}

func ctrl_1__pkg_named(a int) (r int) {rt.P("carrier/carrier.go:22:6 ctrl_1__pkg_named")
	defer func() {rt.P("carrier/carrier.go:23:8 func-lit")
		r += a
	}()
	return 0
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:29:6 CtxPkgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__pkg_named(a)
	sink(r)
}

func flow_defer_result_string__pkg_named(a string) (r string) {rt.P("carrier/carrier.go:37:6 flow_defer_result_string__pkg_named")
	defer func() {rt.P("carrier/carrier.go:38:8 func-lit")
		r += a
	}()
	return ""
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:44:6 CtxPkgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__pkg_named(a)
	sinkString(r)
}

func ctrl_2__pkg_named(a string) (r string) {rt.P("carrier/carrier.go:52:6 ctrl_2__pkg_named")
	defer func() {rt.P("carrier/carrier.go:53:8 func-lit")
		r += a
	}()
	return ""
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:59:6 CtxPkgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__pkg_named(a)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
