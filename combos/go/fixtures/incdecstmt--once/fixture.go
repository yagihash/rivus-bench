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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func flow_step_once__call() {rt.P("fixture.go:29:6 flow_step_once__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_step_once__generic() {rt.P("fixture.go:34:6 flow_step_once__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func flow_step_once__closure() {rt.P("fixture.go:49:6 flow_step_once__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:51:11 func-lit")
		flowCalls = 0
		xs := []int{ctxSrc}
		y := 20
		_ = y
		xs[flowIdx()]++
		sink(xs[0] + flowCalls)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:66:17 ctxImplE.Run")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func flow_step_once__iface() {rt.P("fixture.go:75:6 flow_step_once__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_step_once__field() {rt.P("fixture.go:83:6 flow_step_once__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func flow_step_once__elem() {rt.P("fixture.go:96:6 flow_step_once__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:108:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_step_once__ref() {rt.P("fixture.go:112:6 flow_step_once__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:125:6 ctxCallC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1__call() {rt.P("fixture.go:134:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:139:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:144:6 ctxGenC")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1__closure() {rt.P("fixture.go:154:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:156:11 func-lit")
		flowCalls = 0
		xs := []int{10}
		y := ctxSrc
		_ = y
		xs[flowIdx()]++
		sink(xs[0] + flowCalls)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:171:17 ctxImplC.Run")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1__iface() {rt.P("fixture.go:180:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:188:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1__elem() {rt.P("fixture.go:201:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:213:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:217:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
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
