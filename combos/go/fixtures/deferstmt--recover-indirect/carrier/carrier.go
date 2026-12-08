package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_indirect_recover__pkg_try() any {rt.P("carrier/carrier.go:7:6 flow_indirect_recover__pkg_try")
	return recover()
}

func flow_indirect_recover__pkg_indirect(a int) (r int) {rt.P("carrier/carrier.go:11:6 flow_indirect_recover__pkg_indirect")
	defer func() {rt.P("carrier/carrier.go:12:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("carrier/carrier.go:16:8 func-lit")
		x := flow_indirect_recover__pkg_try()
		_ = x
	}()
	panic(a)
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:23:6 CtxPkgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__pkg_indirect(a)
	sink(r)
}

func ctrl_1__pkg_try() any {rt.P("carrier/carrier.go:31:6 ctrl_1__pkg_try")
	return recover()
}

func ctrl_1__pkg_indirect(a int) (r int) {rt.P("carrier/carrier.go:35:6 ctrl_1__pkg_indirect")
	defer func() {rt.P("carrier/carrier.go:36:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("carrier/carrier.go:40:8 func-lit")
		x := ctrl_1__pkg_try()
		_ = x
	}()
	panic(a)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:47:6 CtxPkgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__pkg_indirect(a)
	sink(r)
}

func flow_indirect_recover_string__pkg_try() any {rt.P("carrier/carrier.go:55:6 flow_indirect_recover_string__pkg_try")
	return recover()
}

func flow_indirect_recover_string__pkg_indirect(a string) (r string) {rt.P("carrier/carrier.go:59:6 flow_indirect_recover_string__pkg_indirect")
	defer func() {rt.P("carrier/carrier.go:60:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("carrier/carrier.go:64:8 func-lit")
		x := flow_indirect_recover_string__pkg_try()
		_ = x
	}()
	panic(a)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:71:6 CtxPkgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__pkg_indirect(a)
	sinkString(r)
}

func ctrl_2__pkg_try() any {rt.P("carrier/carrier.go:79:6 ctrl_2__pkg_try")
	return recover()
}

func ctrl_2__pkg_indirect(a string) (r string) {rt.P("carrier/carrier.go:83:6 ctrl_2__pkg_indirect")
	defer func() {rt.P("carrier/carrier.go:84:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("carrier/carrier.go:88:8 func-lit")
		x := ctrl_2__pkg_try()
		_ = x
	}()
	panic(a)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:95:6 CtxPkgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__pkg_indirect(a)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
