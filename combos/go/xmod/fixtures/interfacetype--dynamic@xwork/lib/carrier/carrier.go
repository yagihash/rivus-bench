package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_dynamic_first__xwork_get interface{ get() int }

type flow_dynamic_first__xwork_x struct{ n int }

func (x flow_dynamic_first__xwork_x) get() int {rt.P("lib/carrier/carrier.go:11:38 flow_dynamic_first__xwork_x.get")
	return x.n
}

type flow_dynamic_first__xwork_y struct{ n int }

func (y flow_dynamic_first__xwork_y) get() int {rt.P("lib/carrier/carrier.go:17:38 flow_dynamic_first__xwork_y.get")
	return y.n + -5
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:21:6 CtxXworkE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__xwork_get = flow_dynamic_first__xwork_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__xwork_y{n: y}
	}
	r := i.get()
	sink(r)
}

type flow_dynamic_first_string__xwork_get interface{ get() string }

type flow_dynamic_first_string__xwork_x struct{ n string }

func (x flow_dynamic_first_string__xwork_x) get() string {rt.P("lib/carrier/carrier.go:38:45 flow_dynamic_first_string__xwork_x.get")
	return x.n
}

type flow_dynamic_first_string__xwork_y struct{ n string }

func (y flow_dynamic_first_string__xwork_y) get() string {rt.P("lib/carrier/carrier.go:44:45 flow_dynamic_first_string__xwork_y.get")
	return y.n + "mark"
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:48:6 CtxXworkSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__xwork_get = flow_dynamic_first_string__xwork_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__xwork_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
