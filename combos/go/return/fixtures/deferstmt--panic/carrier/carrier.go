package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_panic_value__pkg_recover(a int) (r int) {rt.P("carrier/carrier.go:7:6 flow_panic_value__pkg_recover")
	defer func() {rt.P("carrier/carrier.go:8:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__pkg_recover(a)
	return r
}

func ctrl_1__pkg_recover(a int) (r int) {rt.P("carrier/carrier.go:23:6 ctrl_1__pkg_recover")
	defer func() {rt.P("carrier/carrier.go:24:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__pkg_recover(a)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
