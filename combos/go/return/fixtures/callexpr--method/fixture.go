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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	acc := flowAccflow_method_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return r
}

func flow_method_receiver__call() {rt.P("fixture.go:28:6 flow_method_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowAccflow_method_receiver__generic struct{ base int }

func (a flowAccflow_method_receiver__generic) add(n int) int {rt.P("fixture.go:36:47 flowAccflow_method_receiver__generic.add")
	return a.base + n
}

func flow_method_receiver__generic() {rt.P("fixture.go:40:6 flow_method_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAccflow_method_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return r
}

type flowAccflow_method_receiver__closure struct{ base int }

func (a flowAccflow_method_receiver__closure) add(n int) int {rt.P("fixture.go:58:47 flowAccflow_method_receiver__closure.add")
	return a.base + n
}

func flow_method_receiver__closure() {rt.P("fixture.go:62:6 flow_method_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:64:11 func-lit")
		acc := flowAccflow_method_receiver__closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := acc.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAccflow_method_receiver__iface struct{ base int }

func (a flowAccflow_method_receiver__iface) add(n int) int {rt.P("fixture.go:78:45 flowAccflow_method_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:86:17 ctxImplE.Run")
	acc := flowAccflow_method_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return r
}

func flow_method_receiver__iface() {rt.P("fixture.go:95:6 flow_method_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAccflow_method_receiver__field struct{ base int }

func (a flowAccflow_method_receiver__field) add(n int) int {rt.P("fixture.go:104:45 flowAccflow_method_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:110:22 ctxBoxE.Run")
	acc := flowAccflow_method_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	ctxB.f = r
}

func flow_method_receiver__field() {rt.P("fixture.go:119:6 flow_method_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAccflow_method_receiver__elem struct{ base int }

func (a flowAccflow_method_receiver__elem) add(n int) int {rt.P("fixture.go:129:44 flowAccflow_method_receiver__elem.add")
	return a.base + n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:133:6 ctxElemE")
	acc := flowAccflow_method_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return []int{r}
}

func flow_method_receiver__elem() {rt.P("fixture.go:142:6 flow_method_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAccflow_method_receiver__ref struct{ base int }

func (a flowAccflow_method_receiver__ref) add(n int) int {rt.P("fixture.go:151:43 flowAccflow_method_receiver__ref.add")
	return a.base + n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:155:6 ctxOutE")
	acc := flowAccflow_method_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	*ctxO = r
}

func flow_method_receiver__ref() {rt.P("fixture.go:164:6 flow_method_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAccctrl_1__call struct{ base int }

func (a flowAccctrl_1__call) add(n int) int {rt.P("fixture.go:174:30 flowAccctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:178:6 ctxCallC")
	acc := flowAccctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:187:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowAccctrl_1__generic struct{ base int }

func (a flowAccctrl_1__generic) add(n int) int {rt.P("fixture.go:195:33 flowAccctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:199:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:205:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAccctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return r
}

type flowAccctrl_1__closure struct{ base int }

func (a flowAccctrl_1__closure) add(n int) int {rt.P("fixture.go:217:33 flowAccctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:221:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:223:11 func-lit")
		acc := flowAccctrl_1__closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := acc.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAccctrl_1__iface struct{ base int }

func (a flowAccctrl_1__iface) add(n int) int {rt.P("fixture.go:237:31 flowAccctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:245:17 ctxImplC.Run")
	acc := flowAccctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:254:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAccctrl_1__field struct{ base int }

func (a flowAccctrl_1__field) add(n int) int {rt.P("fixture.go:263:31 flowAccctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:269:22 ctxBoxC.Run")
	acc := flowAccctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:278:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAccctrl_1__elem struct{ base int }

func (a flowAccctrl_1__elem) add(n int) int {rt.P("fixture.go:288:30 flowAccctrl_1__elem.add")
	return a.base + n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:292:6 ctxElemC")
	acc := flowAccctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:301:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAccctrl_1__ref struct{ base int }

func (a flowAccctrl_1__ref) add(n int) int {rt.P("fixture.go:310:29 flowAccctrl_1__ref.add")
	return a.base + n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:314:6 ctxOutC")
	acc := flowAccctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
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
