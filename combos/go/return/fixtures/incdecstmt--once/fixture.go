package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

var flowCalls int

func flowIdx() int {rt.P("fixture.go:15:6 flowIdx")
	flowCalls++
	return 0
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func flow_step_once__call() {rt.P("fixture.go:29:6 flow_step_once__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_step_once__generic() {rt.P("fixture.go:35:6 flow_step_once__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func flow_step_once__closure() {rt.P("fixture.go:51:6 flow_step_once__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:53:11 func-lit")
		flowCalls = 0
		xs := []int{ctxSrc}
		y := 20
		_ = y
		xs[flowIdx()]++
		return xs[0] + flowCalls
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:69:17 ctxImplE.Run")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func flow_step_once__iface() {rt.P("fixture.go:78:6 flow_step_once__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:87:22 ctxBoxE.Run")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	ctxB.f = xs[0] + flowCalls
}

func flow_step_once__field() {rt.P("fixture.go:96:6 flow_step_once__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:104:6 ctxElemE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return []int{xs[0] + flowCalls}
}

func flow_step_once__elem() {rt.P("fixture.go:113:6 flow_step_once__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:120:6 ctxOutE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	*ctxO = xs[0] + flowCalls
}

func flow_step_once__ref() {rt.P("fixture.go:129:6 flow_step_once__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:137:6 ctxCallC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func ctrl_1__call() {rt.P("fixture.go:146:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:152:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:158:6 ctxGenC")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func ctrl_1__closure() {rt.P("fixture.go:168:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:170:11 func-lit")
		flowCalls = 0
		xs := []int{10}
		y := ctxSrc
		_ = y
		xs[flowIdx()]++
		return xs[0] + flowCalls
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:186:17 ctxImplC.Run")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func ctrl_1__iface() {rt.P("fixture.go:195:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:204:22 ctxBoxC.Run")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	ctxB.f = xs[0] + flowCalls
}

func ctrl_1__field() {rt.P("fixture.go:213:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:221:6 ctxElemC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return []int{xs[0] + flowCalls}
}

func ctrl_1__elem() {rt.P("fixture.go:230:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:237:6 ctxOutC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	*ctxO = xs[0] + flowCalls
}

func ctrl_1__ref() {rt.P("fixture.go:246:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_step_once__call": flow_step_once__call,
	"flow_step_once__generic": flow_step_once__generic,
	"flow_step_once__closure": flow_step_once__closure,
	"flow_step_once__iface": flow_step_once__iface,
	"flow_step_once__field": flow_step_once__field,
	"flow_step_once__elem": flow_step_once__elem,
	"flow_step_once__ref": flow_step_once__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
