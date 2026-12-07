package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_bound_receiver__call struct{ base int }

func (a flowAcc_flow_bound_receiver__call) add(n int) int {rt.P("fixture.go:15:44 flowAcc_flow_bound_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	acc := flowAcc_flow_bound_receiver__call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__call() {rt.P("fixture.go:28:6 flow_bound_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAcc_flow_bound_receiver__generic struct{ base int }

func (a flowAcc_flow_bound_receiver__generic) add(n int) int {rt.P("fixture.go:35:47 flowAcc_flow_bound_receiver__generic.add")
	return a.base + n
}

func flow_bound_receiver__generic() {rt.P("fixture.go:39:6 flow_bound_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAcc_flow_bound_receiver__generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver__closure struct{ base int }

func (a flowAcc_flow_bound_receiver__closure) add(n int) int {rt.P("fixture.go:56:47 flowAcc_flow_bound_receiver__closure.add")
	return a.base + n
}

func flow_bound_receiver__closure() {rt.P("fixture.go:60:6 flow_bound_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:62:11 func-lit")
		acc := flowAcc_flow_bound_receiver__closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__iface struct{ base int }

func (a flowAcc_flow_bound_receiver__iface) add(n int) int {rt.P("fixture.go:75:45 flowAcc_flow_bound_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:83:17 ctxImplE.Run")
	acc := flowAcc_flow_bound_receiver__iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__iface() {rt.P("fixture.go:92:6 flow_bound_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__field struct{ base int }

func (a flowAcc_flow_bound_receiver__field) add(n int) int {rt.P("fixture.go:100:45 flowAcc_flow_bound_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_bound_receiver__field() {rt.P("fixture.go:106:6 flow_bound_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_flow_bound_receiver__field{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver__elem struct{ base int }

func (a flowAcc_flow_bound_receiver__elem) add(n int) int {rt.P("fixture.go:121:44 flowAcc_flow_bound_receiver__elem.add")
	return a.base + n
}

func flow_bound_receiver__elem() {rt.P("fixture.go:125:6 flow_bound_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_flow_bound_receiver__elem{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver__ref struct{ base int }

func (a flowAcc_flow_bound_receiver__ref) add(n int) int {rt.P("fixture.go:139:43 flowAcc_flow_bound_receiver__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:143:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_bound_receiver__ref() {rt.P("fixture.go:147:6 flow_bound_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_flow_bound_receiver__ref{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__call struct{ base int }

func (a flowAcc_ctrl_1__call) add(n int) int {rt.P("fixture.go:162:31 flowAcc_ctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:166:6 ctxCallC")
	acc := flowAcc_ctrl_1__call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:175:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowAcc_ctrl_1__generic struct{ base int }

func (a flowAcc_ctrl_1__generic) add(n int) int {rt.P("fixture.go:182:34 flowAcc_ctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:186:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:191:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAcc_ctrl_1__generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__closure struct{ base int }

func (a flowAcc_ctrl_1__closure) add(n int) int {rt.P("fixture.go:203:34 flowAcc_ctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:207:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:209:11 func-lit")
		acc := flowAcc_ctrl_1__closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_ctrl_1__iface struct{ base int }

func (a flowAcc_ctrl_1__iface) add(n int) int {rt.P("fixture.go:222:32 flowAcc_ctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:230:17 ctxImplC.Run")
	acc := flowAcc_ctrl_1__iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__field struct{ base int }

func (a flowAcc_ctrl_1__field) add(n int) int {rt.P("fixture.go:247:32 flowAcc_ctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:253:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_ctrl_1__field{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__elem struct{ base int }

func (a flowAcc_ctrl_1__elem) add(n int) int {rt.P("fixture.go:268:31 flowAcc_ctrl_1__elem.add")
	return a.base + n
}

func ctrl_1__elem() {rt.P("fixture.go:272:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_ctrl_1__elem{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__ref struct{ base int }

func (a flowAcc_ctrl_1__ref) add(n int) int {rt.P("fixture.go:286:30 flowAcc_ctrl_1__ref.add")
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
	acc := flowAcc_ctrl_1__ref{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_bound_receiver__call": flow_bound_receiver__call,
	"flow_bound_receiver__generic": flow_bound_receiver__generic,
	"flow_bound_receiver__closure": flow_bound_receiver__closure,
	"flow_bound_receiver__iface": flow_bound_receiver__iface,
	"flow_bound_receiver__field": flow_bound_receiver__field,
	"flow_bound_receiver__elem": flow_bound_receiver__elem,
	"flow_bound_receiver__ref": flow_bound_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
