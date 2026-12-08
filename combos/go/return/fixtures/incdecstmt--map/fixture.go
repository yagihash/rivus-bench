package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	return m[0]
}

func flow_step_elem__call() {rt.P("fixture.go:21:6 flow_step_elem__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_step_elem__generic() {rt.P("fixture.go:27:6 flow_step_elem__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	return m[0]
}

func flow_step_elem__closure() {rt.P("fixture.go:42:6 flow_step_elem__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:44:11 func-lit")
		m := map[int]int{0: ctxSrc}
		y := 20
		_ = y
		m[0]++
		return m[0]
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:59:17 ctxImplE.Run")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	return m[0]
}

func flow_step_elem__iface() {rt.P("fixture.go:67:6 flow_step_elem__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:76:22 ctxBoxE.Run")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	ctxB.f = m[0]
}

func flow_step_elem__field() {rt.P("fixture.go:84:6 flow_step_elem__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:92:6 ctxElemE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	return []int{m[0]}
}

func flow_step_elem__elem() {rt.P("fixture.go:100:6 flow_step_elem__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:107:6 ctxOutE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	*ctxO = m[0]
}

func flow_step_elem__ref() {rt.P("fixture.go:115:6 flow_step_elem__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:123:6 ctxCallC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	return m[0]
}

func ctrl_1__call() {rt.P("fixture.go:131:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:137:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:143:6 ctxGenC")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	return m[0]
}

func ctrl_1__closure() {rt.P("fixture.go:152:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:154:11 func-lit")
		m := map[int]int{0: 10}
		y := ctxSrc
		_ = y
		m[0]++
		return m[0]
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:169:17 ctxImplC.Run")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	return m[0]
}

func ctrl_1__iface() {rt.P("fixture.go:177:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:186:22 ctxBoxC.Run")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	ctxB.f = m[0]
}

func ctrl_1__field() {rt.P("fixture.go:194:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:202:6 ctxElemC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	return []int{m[0]}
}

func ctrl_1__elem() {rt.P("fixture.go:210:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:217:6 ctxOutC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	*ctxO = m[0]
}

func ctrl_1__ref() {rt.P("fixture.go:225:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_step_elem__call": flow_step_elem__call,
	"flow_step_elem__generic": flow_step_elem__generic,
	"flow_step_elem__closure": flow_step_elem__closure,
	"flow_step_elem__iface": flow_step_elem__iface,
	"flow_step_elem__field": flow_step_elem__field,
	"flow_step_elem__elem": flow_step_elem__elem,
	"flow_step_elem__ref": flow_step_elem__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
