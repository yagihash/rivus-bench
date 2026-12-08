package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flowAccflow_method_receiver__pkg struct{ base int }

func (a flowAccflow_method_receiver__pkg) add(n int) int {rt.P("carrier/carrier.go:9:43 flowAccflow_method_receiver__pkg.add")
	return a.base + n
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:13:6 CtxPkgE")
	acc := flowAccflow_method_receiver__pkg{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__pkg struct{ base int }

func (a flowAccctrl_1__pkg) add(n int) int {rt.P("carrier/carrier.go:24:29 flowAccctrl_1__pkg.add")
	return a.base + n
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:28:6 CtxPkgC")
	acc := flowAccctrl_1__pkg{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver_string__pkg struct{ base string }

func (a flowAccflow_method_receiver_string__pkg) add(n string) string {rt.P("carrier/carrier.go:39:50 flowAccflow_method_receiver_string__pkg.add")
	return a.base + n
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:43:6 CtxPkgSE")
	acc := flowAccflow_method_receiver_string__pkg{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccctrl_2__pkg struct{ base string }

func (a flowAccctrl_2__pkg) add(n string) string {rt.P("carrier/carrier.go:54:29 flowAccctrl_2__pkg.add")
	return a.base + n
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:58:6 CtxPkgSC")
	acc := flowAccctrl_2__pkg{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
