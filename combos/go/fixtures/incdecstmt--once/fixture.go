package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/incdecstmt--once/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func flow_step_once__call() {rt.P("fixture.go:30:6 flow_step_once__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_step_once__generic() {rt.P("fixture.go:35:6 flow_step_once__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func flow_step_once__file() {rt.P("fixture.go:50:6 flow_step_once__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_step_once__pkg() {rt.P("fixture.go:55:6 flow_step_once__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_step_once__closure() {rt.P("fixture.go:60:6 flow_step_once__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:62:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:77:17 ctxImplE.Run")
	flowCalls = 0
	xs := []int{ctxSrc}
	y := 20
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func flow_step_once__iface() {rt.P("fixture.go:86:6 flow_step_once__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_step_once__field() {rt.P("fixture.go:94:6 flow_step_once__field")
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

func flow_step_once__elem() {rt.P("fixture.go:107:6 flow_step_once__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:119:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_step_once__ref() {rt.P("fixture.go:123:6 flow_step_once__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:136:6 ctxCallC")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1__call() {rt.P("fixture.go:145:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:150:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:155:6 ctxGenC")
	ctxSrc := int(ctxP)
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1__file() {rt.P("fixture.go:165:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:170:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:175:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:177:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:192:17 ctxImplC.Run")
	flowCalls = 0
	xs := []int{10}
	y := ctxSrc
	_ = y
	xs[flowIdx()]++
	sink(xs[0] + flowCalls)
}

func ctrl_1__iface() {rt.P("fixture.go:201:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:209:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:222:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:234:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:238:6 ctrl_1__ref")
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
