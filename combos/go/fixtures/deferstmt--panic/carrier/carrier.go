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

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:15:6 CtxPkgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__pkg_recover(a)
	sink(r)
}

func ctrl_1__pkg_recover(a int) (r int) {rt.P("carrier/carrier.go:23:6 ctrl_1__pkg_recover")
	defer func() {rt.P("carrier/carrier.go:24:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:31:6 CtxPkgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__pkg_recover(a)
	sink(r)
}

func flow_panic_value_string__pkg_recover(a string) (r string) {rt.P("carrier/carrier.go:39:6 flow_panic_value_string__pkg_recover")
	defer func() {rt.P("carrier/carrier.go:40:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:47:6 CtxPkgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__pkg_recover(a)
	sinkString(r)
}

func ctrl_2__pkg_recover(a string) (r string) {rt.P("carrier/carrier.go:55:6 ctrl_2__pkg_recover")
	defer func() {rt.P("carrier/carrier.go:56:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:63:6 CtxPkgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__pkg_recover(a)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
