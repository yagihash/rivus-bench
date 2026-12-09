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

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
