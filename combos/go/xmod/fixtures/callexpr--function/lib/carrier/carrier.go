package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowPickflow_call_first__xmod(a, b int) int {rt.P("lib/carrier/carrier.go:7:6 flowPickflow_call_first__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__xmod(x, y)
	sink(r)
}

func flowPickctrl_1__xmod(a, b int) int {rt.P("lib/carrier/carrier.go:23:6 flowPickctrl_1__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:30:6 CtxXmodC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__xmod(x, y)
	sink(r)
}

func flowPickflow_call_first_string__xmod(a, b string) string {rt.P("lib/carrier/carrier.go:39:6 flowPickflow_call_first_string__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:46:6 CtxXmodSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__xmod(x, y)
	sinkString(r)
}

func flowPickctrl_2__xmod(a, b string) string {rt.P("lib/carrier/carrier.go:55:6 flowPickctrl_2__xmod")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:62:6 CtxXmodSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__xmod(x, y)
	sinkString(r)
}

func flowPickflow_call_first__xmod_deep(a, b int) int {rt.P("lib/carrier/carrier.go:71:6 flowPickflow_call_first__xmod_deep")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodDeepE(ctxSrc int) {rt.P("lib/carrier/carrier.go:78:6 CtxXmodDeepE")
	ctxXmodInnerE(ctxSrc)
}

func ctxXmodInnerE(ctxSrc int) {rt.P("lib/carrier/carrier.go:82:6 ctxXmodInnerE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__xmod_deep(x, y)
	sink(r)
}

func flowPickflow_call_first__xmod_method(a, b int) int {rt.P("lib/carrier/carrier.go:91:6 flowPickflow_call_first__xmod_method")
	if rt.D() {
		return b
	}
	return a
}

type ClientE struct{}

func (ClientE) Open(ctxSrc int) {rt.P("lib/carrier/carrier.go:100:16 ClientE.Open")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__xmod_method(x, y)
	sink(r)
}

func flowPickctrl_1__xmod_deep(a, b int) int {rt.P("lib/carrier/carrier.go:109:6 flowPickctrl_1__xmod_deep")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodDeepC(ctxSrc int) {rt.P("lib/carrier/carrier.go:116:6 CtxXmodDeepC")
	ctxXmodInnerC(ctxSrc)
}

func ctxXmodInnerC(ctxSrc int) {rt.P("lib/carrier/carrier.go:120:6 ctxXmodInnerC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__xmod_deep(x, y)
	sink(r)
}

func flowPickctrl_1__xmod_method(a, b int) int {rt.P("lib/carrier/carrier.go:129:6 flowPickctrl_1__xmod_method")
	if rt.D() {
		return b
	}
	return a
}

type ClientC struct{}

func (ClientC) Open(ctxSrc int) {rt.P("lib/carrier/carrier.go:138:16 ClientC.Open")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__xmod_method(x, y)
	sink(r)
}

func flowPickflow_call_first_string__xmod_deep(a, b string) string {rt.P("lib/carrier/carrier.go:147:6 flowPickflow_call_first_string__xmod_deep")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodDeepSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:154:6 CtxXmodDeepSE")
	ctxXmodInnerSE(ctxSrc)
}

func ctxXmodInnerSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:158:6 ctxXmodInnerSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__xmod_deep(x, y)
	sinkString(r)
}

func flowPickflow_call_first_string__xmod_method(a, b string) string {rt.P("lib/carrier/carrier.go:167:6 flowPickflow_call_first_string__xmod_method")
	if rt.D() {
		return b
	}
	return a
}

type ClientSE struct{}

func (ClientSE) Open(ctxSrc string) {rt.P("lib/carrier/carrier.go:176:17 ClientSE.Open")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__xmod_method(x, y)
	sinkString(r)
}

func flowPickctrl_2__xmod_deep(a, b string) string {rt.P("lib/carrier/carrier.go:185:6 flowPickctrl_2__xmod_deep")
	if rt.D() {
		return b
	}
	return a
}

func CtxXmodDeepSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:192:6 CtxXmodDeepSC")
	ctxXmodInnerSC(ctxSrc)
}

func ctxXmodInnerSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:196:6 ctxXmodInnerSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__xmod_deep(x, y)
	sinkString(r)
}

func flowPickctrl_2__xmod_method(a, b string) string {rt.P("lib/carrier/carrier.go:205:6 flowPickctrl_2__xmod_method")
	if rt.D() {
		return b
	}
	return a
}

type ClientSC struct{}

func (ClientSC) Open(ctxSrc string) {rt.P("lib/carrier/carrier.go:214:17 ClientSC.Open")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__xmod_method(x, y)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
