package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_panic_value__xwork_recover(a int) (r int) {rt.P("lib/carrier/carrier.go:7:6 flow_panic_value__xwork_recover")
	defer func() {rt.P("lib/carrier/carrier.go:8:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:15:6 CtxXworkE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__xwork_recover(a)
	sink(r)
}

func flow_panic_value_string__xwork_recover(a string) (r string) {rt.P("lib/carrier/carrier.go:23:6 flow_panic_value_string__xwork_recover")
	defer func() {rt.P("lib/carrier/carrier.go:24:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:31:6 CtxXworkSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__xwork_recover(a)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
