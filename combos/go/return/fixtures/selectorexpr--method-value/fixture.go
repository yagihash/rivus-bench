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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	acc := flowAcc_flow_bound_receiver__call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__call() {rt.P("fixture.go:28:6 flow_bound_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__generic struct{ base int }

func (a flowAcc_flow_bound_receiver__generic) add(n int) int {rt.P("fixture.go:36:47 flowAcc_flow_bound_receiver__generic.add")
	return a.base + n
}

func flow_bound_receiver__generic() {rt.P("fixture.go:40:6 flow_bound_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAcc_flow_bound_receiver__generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

type flowAcc_flow_bound_receiver__closure struct{ base int }

func (a flowAcc_flow_bound_receiver__closure) add(n int) int {rt.P("fixture.go:58:47 flowAcc_flow_bound_receiver__closure.add")
	return a.base + n
}

func flow_bound_receiver__closure() {rt.P("fixture.go:62:6 flow_bound_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:64:11 func-lit")
		acc := flowAcc_flow_bound_receiver__closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__iface struct{ base int }

func (a flowAcc_flow_bound_receiver__iface) add(n int) int {rt.P("fixture.go:78:45 flowAcc_flow_bound_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:86:17 ctxImplE.Run")
	acc := flowAcc_flow_bound_receiver__iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__iface() {rt.P("fixture.go:95:6 flow_bound_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_bound_receiver__field struct{ base int }

func (a flowAcc_flow_bound_receiver__field) add(n int) int {rt.P("fixture.go:104:45 flowAcc_flow_bound_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:110:22 ctxBoxE.Run")
	acc := flowAcc_flow_bound_receiver__field{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	ctxB.f = r
}

func flow_bound_receiver__field() {rt.P("fixture.go:119:6 flow_bound_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__elem struct{ base int }

func (a flowAcc_flow_bound_receiver__elem) add(n int) int {rt.P("fixture.go:129:44 flowAcc_flow_bound_receiver__elem.add")
	return a.base + n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:133:6 ctxElemE")
	acc := flowAcc_flow_bound_receiver__elem{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return []int{r}
}

func flow_bound_receiver__elem() {rt.P("fixture.go:142:6 flow_bound_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__ref struct{ base int }

func (a flowAcc_flow_bound_receiver__ref) add(n int) int {rt.P("fixture.go:151:43 flowAcc_flow_bound_receiver__ref.add")
	return a.base + n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:155:6 ctxOutE")
	acc := flowAcc_flow_bound_receiver__ref{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	*ctxO = r
}

func flow_bound_receiver__ref() {rt.P("fixture.go:164:6 flow_bound_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAcc_ctrl_1__call struct{ base int }

func (a flowAcc_ctrl_1__call) add(n int) int {rt.P("fixture.go:174:31 flowAcc_ctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:178:6 ctxCallC")
	acc := flowAcc_ctrl_1__call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:187:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowAcc_ctrl_1__generic struct{ base int }

func (a flowAcc_ctrl_1__generic) add(n int) int {rt.P("fixture.go:195:34 flowAcc_ctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:199:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:205:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAcc_ctrl_1__generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

type flowAcc_ctrl_1__closure struct{ base int }

func (a flowAcc_ctrl_1__closure) add(n int) int {rt.P("fixture.go:217:34 flowAcc_ctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:221:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:223:11 func-lit")
		acc := flowAcc_ctrl_1__closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__iface struct{ base int }

func (a flowAcc_ctrl_1__iface) add(n int) int {rt.P("fixture.go:237:32 flowAcc_ctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:245:17 ctxImplC.Run")
	acc := flowAcc_ctrl_1__iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:254:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__field struct{ base int }

func (a flowAcc_ctrl_1__field) add(n int) int {rt.P("fixture.go:263:32 flowAcc_ctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:269:22 ctxBoxC.Run")
	acc := flowAcc_ctrl_1__field{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:278:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_ctrl_1__elem struct{ base int }

func (a flowAcc_ctrl_1__elem) add(n int) int {rt.P("fixture.go:288:31 flowAcc_ctrl_1__elem.add")
	return a.base + n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:292:6 ctxElemC")
	acc := flowAcc_ctrl_1__elem{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:301:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAcc_ctrl_1__ref struct{ base int }

func (a flowAcc_ctrl_1__ref) add(n int) int {rt.P("fixture.go:310:30 flowAcc_ctrl_1__ref.add")
	return a.base + n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:314:6 ctxOutC")
	acc := flowAcc_ctrl_1__ref{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:323:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
