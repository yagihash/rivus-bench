package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAccflow_method_receiver__call struct{ base int }

func (a flowAccflow_method_receiver__call) add(n int) int {rt.P("fixture.go:15:44 flowAccflow_method_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	acc := flowAccflow_method_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

func flow_method_receiver__call() {rt.P("fixture.go:28:6 flow_method_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAccflow_method_receiver__generic struct{ base int }

func (a flowAccflow_method_receiver__generic) add(n int) int {rt.P("fixture.go:35:47 flowAccflow_method_receiver__generic.add")
	return a.base + n
}

func flow_method_receiver__generic() {rt.P("fixture.go:39:6 flow_method_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAccflow_method_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver__closure struct{ base int }

func (a flowAccflow_method_receiver__closure) add(n int) int {rt.P("fixture.go:56:47 flowAccflow_method_receiver__closure.add")
	return a.base + n
}

func flow_method_receiver__closure() {rt.P("fixture.go:60:6 flow_method_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:62:11 func-lit")
		acc := flowAccflow_method_receiver__closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := acc.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAccflow_method_receiver__iface struct{ base int }

func (a flowAccflow_method_receiver__iface) add(n int) int {rt.P("fixture.go:75:45 flowAccflow_method_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:83:17 ctxImplE.Run")
	acc := flowAccflow_method_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

func flow_method_receiver__iface() {rt.P("fixture.go:92:6 flow_method_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAccflow_method_receiver__field struct{ base int }

func (a flowAccflow_method_receiver__field) add(n int) int {rt.P("fixture.go:100:45 flowAccflow_method_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_method_receiver__field() {rt.P("fixture.go:106:6 flow_method_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAccflow_method_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver__elem struct{ base int }

func (a flowAccflow_method_receiver__elem) add(n int) int {rt.P("fixture.go:121:44 flowAccflow_method_receiver__elem.add")
	return a.base + n
}

func flow_method_receiver__elem() {rt.P("fixture.go:125:6 flow_method_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAccflow_method_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver__ref struct{ base int }

func (a flowAccflow_method_receiver__ref) add(n int) int {rt.P("fixture.go:139:43 flowAccflow_method_receiver__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:143:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_method_receiver__ref() {rt.P("fixture.go:147:6 flow_method_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAccflow_method_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__call struct{ base int }

func (a flowAccctrl_1__call) add(n int) int {rt.P("fixture.go:162:30 flowAccctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:166:6 ctxCallC")
	acc := flowAccctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:175:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowAccctrl_1__generic struct{ base int }

func (a flowAccctrl_1__generic) add(n int) int {rt.P("fixture.go:182:33 flowAccctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:186:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:191:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAccctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__closure struct{ base int }

func (a flowAccctrl_1__closure) add(n int) int {rt.P("fixture.go:203:33 flowAccctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:207:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:209:11 func-lit")
		acc := flowAccctrl_1__closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := acc.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAccctrl_1__iface struct{ base int }

func (a flowAccctrl_1__iface) add(n int) int {rt.P("fixture.go:222:31 flowAccctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:230:17 ctxImplC.Run")
	acc := flowAccctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowAccctrl_1__field struct{ base int }

func (a flowAccctrl_1__field) add(n int) int {rt.P("fixture.go:247:31 flowAccctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:253:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAccctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__elem struct{ base int }

func (a flowAccctrl_1__elem) add(n int) int {rt.P("fixture.go:268:30 flowAccctrl_1__elem.add")
	return a.base + n
}

func ctrl_1__elem() {rt.P("fixture.go:272:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAccctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__ref struct{ base int }

func (a flowAccctrl_1__ref) add(n int) int {rt.P("fixture.go:286:29 flowAccctrl_1__ref.add")
	return a.base + n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:290:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:294:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAccctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_method_receiver__call": flow_method_receiver__call,
	"flow_method_receiver__generic": flow_method_receiver__generic,
	"flow_method_receiver__closure": flow_method_receiver__closure,
	"flow_method_receiver__iface": flow_method_receiver__iface,
	"flow_method_receiver__field": flow_method_receiver__field,
	"flow_method_receiver__elem": flow_method_receiver__elem,
	"flow_method_receiver__ref": flow_method_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
