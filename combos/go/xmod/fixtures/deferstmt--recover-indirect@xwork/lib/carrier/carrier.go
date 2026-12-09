package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_indirect_recover__xwork_try() any {rt.P("lib/carrier/carrier.go:7:6 flow_indirect_recover__xwork_try")
	return recover()
}

func flow_indirect_recover__xwork_indirect(a int) (r int) {rt.P("lib/carrier/carrier.go:11:6 flow_indirect_recover__xwork_indirect")
	defer func() {rt.P("lib/carrier/carrier.go:12:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("lib/carrier/carrier.go:16:8 func-lit")
		x := flow_indirect_recover__xwork_try()
		_ = x
	}()
	panic(a)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:23:6 CtxXworkE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__xwork_indirect(a)
	sink(r)
}

func flow_indirect_recover_string__xwork_try() any {rt.P("lib/carrier/carrier.go:31:6 flow_indirect_recover_string__xwork_try")
	return recover()
}

func flow_indirect_recover_string__xwork_indirect(a string) (r string) {rt.P("lib/carrier/carrier.go:35:6 flow_indirect_recover_string__xwork_indirect")
	defer func() {rt.P("lib/carrier/carrier.go:36:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("lib/carrier/carrier.go:40:8 func-lit")
		x := flow_indirect_recover_string__xwork_try()
		_ = x
	}()
	panic(a)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:47:6 CtxXworkSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__xwork_indirect(a)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
