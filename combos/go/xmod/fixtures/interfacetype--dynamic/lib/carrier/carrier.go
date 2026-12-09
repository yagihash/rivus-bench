package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_dynamic_first__xmod_get interface{ get() int }

type flow_dynamic_first__xmod_x struct{ n int }

func (x flow_dynamic_first__xmod_x) get() int {rt.P("lib/carrier/carrier.go:11:37 flow_dynamic_first__xmod_x.get")
	return x.n
}

type flow_dynamic_first__xmod_y struct{ n int }

func (y flow_dynamic_first__xmod_y) get() int {rt.P("lib/carrier/carrier.go:17:37 flow_dynamic_first__xmod_y.get")
	return y.n + -5
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:21:6 CtxXmodE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__xmod_get = flow_dynamic_first__xmod_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__xmod_y{n: y}
	}
	r := i.get()
	sink(r)
}

type ctrl_1__xmod_get interface{ get() int }

type ctrl_1__xmod_x struct{ n int }

func (x ctrl_1__xmod_x) get() int {rt.P("lib/carrier/carrier.go:38:25 ctrl_1__xmod_x.get")
	return x.n
}

type ctrl_1__xmod_y struct{ n int }

func (y ctrl_1__xmod_y) get() int {rt.P("lib/carrier/carrier.go:44:25 ctrl_1__xmod_y.get")
	return y.n + -5
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:48:6 CtxXmodC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__xmod_get = ctrl_1__xmod_x{n: x}
	if rt.D() {
		i = ctrl_1__xmod_y{n: y}
	}
	r := i.get()
	sink(r)
}

type flow_dynamic_first_string__xmod_get interface{ get() string }

type flow_dynamic_first_string__xmod_x struct{ n string }

func (x flow_dynamic_first_string__xmod_x) get() string {rt.P("lib/carrier/carrier.go:65:44 flow_dynamic_first_string__xmod_x.get")
	return x.n
}

type flow_dynamic_first_string__xmod_y struct{ n string }

func (y flow_dynamic_first_string__xmod_y) get() string {rt.P("lib/carrier/carrier.go:71:44 flow_dynamic_first_string__xmod_y.get")
	return y.n + "mark"
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:75:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__xmod_get = flow_dynamic_first_string__xmod_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__xmod_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

type ctrl_2__xmod_get interface{ get() string }

type ctrl_2__xmod_x struct{ n string }

func (x ctrl_2__xmod_x) get() string {rt.P("lib/carrier/carrier.go:92:25 ctrl_2__xmod_x.get")
	return x.n
}

type ctrl_2__xmod_y struct{ n string }

func (y ctrl_2__xmod_y) get() string {rt.P("lib/carrier/carrier.go:98:25 ctrl_2__xmod_y.get")
	return y.n + "mark"
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:102:6 CtxXmodSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__xmod_get = ctrl_2__xmod_x{n: x}
	if rt.D() {
		i = ctrl_2__xmod_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
