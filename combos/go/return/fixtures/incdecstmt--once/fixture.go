package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/incdecstmt--once/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

var flowCalls int

func flowIdx() int {rt.P("fixture.go:16:6 flowIdx")
	flowCalls++
	return 0
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func flow_step_once__call() {rt.P("fixture.go:30:6 flow_step_once__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_step_once__generic() {rt.P("fixture.go:36:6 flow_step_once__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func flow_step_once__file() {rt.P("fixture.go:52:6 flow_step_once__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_step_once__pkg() {rt.P("fixture.go:58:6 flow_step_once__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_step_once__closure() {rt.P("fixture.go:64:6 flow_step_once__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:66:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:82:17 ctxImplE.Run")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func flow_step_once__iface() {rt.P("fixture.go:91:6 flow_step_once__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:100:22 ctxBoxE.Run")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	ctxB.f = xs[0] + flowCalls
}

func flow_step_once__field() {rt.P("fixture.go:109:6 flow_step_once__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:117:6 ctxElemE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	return []int{xs[0] + flowCalls}
}

func flow_step_once__elem() {rt.P("fixture.go:126:6 flow_step_once__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:133:6 ctxOutE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	*ctxO = xs[0] + flowCalls
}

func flow_step_once__ref() {rt.P("fixture.go:142:6 flow_step_once__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:150:6 ctxCallC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func ctrl_1__call() {rt.P("fixture.go:159:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:165:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:171:6 ctxGenC")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func ctrl_1__file() {rt.P("fixture.go:181:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:187:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:193:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:195:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:211:17 ctxImplC.Run")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return xs[0] + flowCalls
}

func ctrl_1__iface() {rt.P("fixture.go:220:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:229:22 ctxBoxC.Run")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	ctxB.f = xs[0] + flowCalls
}

func ctrl_1__field() {rt.P("fixture.go:238:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:246:6 ctxElemC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	return []int{xs[0] + flowCalls}
}

func ctrl_1__elem() {rt.P("fixture.go:255:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:262:6 ctxOutC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	*ctxO = xs[0] + flowCalls
}

func ctrl_1__ref() {rt.P("fixture.go:271:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_step_once__call": flow_step_once__call,
	"flow_step_once__generic": flow_step_once__generic,
	"flow_step_once__file": flow_step_once__file,
	"flow_step_once__pkg": flow_step_once__pkg,
	"flow_step_once__closure": flow_step_once__closure,
	"flow_step_once__iface": flow_step_once__iface,
	"flow_step_once__field": flow_step_once__field,
	"flow_step_once__elem": flow_step_once__elem,
	"flow_step_once__ref": flow_step_once__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
