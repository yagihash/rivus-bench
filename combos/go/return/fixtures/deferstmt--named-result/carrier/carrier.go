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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__pkg_named(a)
	return r
}

func ctrl_1__pkg_named(a int) (r int) {rt.P("carrier/carrier.go:22:6 ctrl_1__pkg_named")
	defer func() {rt.P("carrier/carrier.go:23:8 func-lit")
		r += a
	}()
	return 0
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:29:6 CtxPkgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__pkg_named(a)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
