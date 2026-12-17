package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAccflow_method_receiver__xmod struct{ base int }

func (a flowAccflow_method_receiver__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:9:44 flowAccflow_method_receiver__xmod.add")
	return a.base + n
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:13:6 CtxXmodE")
	acc := flowAccflow_method_receiver__xmod{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__xmod struct{ base int }

func (a flowAccctrl_1__xmod) add(n int) int {rt.P("lib/carrier/carrier.go:24:30 flowAccctrl_1__xmod.add")
	return a.base + n
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodC")
	acc := flowAccctrl_1__xmod{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver_string__xmod struct{ base string }

func (a flowAccflow_method_receiver_string__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:39:51 flowAccflow_method_receiver_string__xmod.add")
	return a.base + n
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:43:6 CtxXmodSE")
	acc := flowAccflow_method_receiver_string__xmod{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccctrl_2__xmod struct{ base string }

func (a flowAccctrl_2__xmod) add(n string) string {rt.P("lib/carrier/carrier.go:54:30 flowAccctrl_2__xmod.add")
	return a.base + n
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodSC")
	acc := flowAccctrl_2__xmod{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccflow_method_receiver__xmod_deep struct{ base int }

func (a flowAccflow_method_receiver__xmod_deep) add(n int) int {rt.P("lib/carrier/carrier.go:69:49 flowAccflow_method_receiver__xmod_deep.add")
	return a.base + n
}

func CtxXmodDeepE(ctxSrc int) {rt.P("lib/carrier/carrier.go:73:6 CtxXmodDeepE")
	ctxXmodInnerE(ctxSrc)
}

func ctxXmodInnerE(ctxSrc int) {rt.P("lib/carrier/carrier.go:77:6 ctxXmodInnerE")
	acc := flowAccflow_method_receiver__xmod_deep{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver__xmod_method struct{ base int }

func (a flowAccflow_method_receiver__xmod_method) add(n int) int {rt.P("lib/carrier/carrier.go:88:51 flowAccflow_method_receiver__xmod_method.add")
	return a.base + n
}

type ClientE struct{}

func (ClientE) Open(ctxSrc int) {rt.P("lib/carrier/carrier.go:94:16 ClientE.Open")
	acc := flowAccflow_method_receiver__xmod_method{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__xmod_deep struct{ base int }

func (a flowAccctrl_1__xmod_deep) add(n int) int {rt.P("lib/carrier/carrier.go:105:35 flowAccctrl_1__xmod_deep.add")
	return a.base + n
}

func CtxXmodDeepC(ctxSrc int) {rt.P("lib/carrier/carrier.go:109:6 CtxXmodDeepC")
	ctxXmodInnerC(ctxSrc)
}

func ctxXmodInnerC(ctxSrc int) {rt.P("lib/carrier/carrier.go:113:6 ctxXmodInnerC")
	acc := flowAccctrl_1__xmod_deep{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__xmod_method struct{ base int }

func (a flowAccctrl_1__xmod_method) add(n int) int {rt.P("lib/carrier/carrier.go:124:37 flowAccctrl_1__xmod_method.add")
	return a.base + n
}

type ClientC struct{}

func (ClientC) Open(ctxSrc int) {rt.P("lib/carrier/carrier.go:130:16 ClientC.Open")
	acc := flowAccctrl_1__xmod_method{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver_string__xmod_deep struct{ base string }

func (a flowAccflow_method_receiver_string__xmod_deep) add(n string) string {rt.P("lib/carrier/carrier.go:141:56 flowAccflow_method_receiver_string__xmod_deep.add")
	return a.base + n
}

func CtxXmodDeepSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:145:6 CtxXmodDeepSE")
	ctxXmodInnerSE(ctxSrc)
}

func ctxXmodInnerSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:149:6 ctxXmodInnerSE")
	acc := flowAccflow_method_receiver_string__xmod_deep{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccflow_method_receiver_string__xmod_method struct{ base string }

func (a flowAccflow_method_receiver_string__xmod_method) add(n string) string {rt.P("lib/carrier/carrier.go:160:58 flowAccflow_method_receiver_string__xmod_method.add")
	return a.base + n
}

type ClientSE struct{}

func (ClientSE) Open(ctxSrc string) {rt.P("lib/carrier/carrier.go:166:17 ClientSE.Open")
	acc := flowAccflow_method_receiver_string__xmod_method{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccctrl_2__xmod_deep struct{ base string }

func (a flowAccctrl_2__xmod_deep) add(n string) string {rt.P("lib/carrier/carrier.go:177:35 flowAccctrl_2__xmod_deep.add")
	return a.base + n
}

func CtxXmodDeepSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:181:6 CtxXmodDeepSC")
	ctxXmodInnerSC(ctxSrc)
}

func ctxXmodInnerSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:185:6 ctxXmodInnerSC")
	acc := flowAccctrl_2__xmod_deep{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccctrl_2__xmod_method struct{ base string }

func (a flowAccctrl_2__xmod_method) add(n string) string {rt.P("lib/carrier/carrier.go:196:37 flowAccctrl_2__xmod_method.add")
	return a.base + n
}

type ClientSC struct{}

func (ClientSC) Open(ctxSrc string) {rt.P("lib/carrier/carrier.go:202:17 ClientSC.Open")
	acc := flowAccctrl_2__xmod_method{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
