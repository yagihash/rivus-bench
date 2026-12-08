package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func flow_array_copy__call() {rt.P("fixture.go:20:6 flow_array_copy__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_array_copy__generic() {rt.P("fixture.go:26:6 flow_array_copy__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:32:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func flow_array_copy__closure() {rt.P("fixture.go:40:6 flow_array_copy__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:42:11 func-lit")
		a := [2]int{ctxSrc, -5}
		b := a
		a[0] = 20
		return b[0]
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:56:17 ctxImplE.Run")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func flow_array_copy__iface() {rt.P("fixture.go:63:6 flow_array_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:72:22 ctxBoxE.Run")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	ctxB.f = b[0]
}

func flow_array_copy__field() {rt.P("fixture.go:79:6 flow_array_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:87:6 ctxElemE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return []int{b[0]}
}

func flow_array_copy__elem() {rt.P("fixture.go:94:6 flow_array_copy__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:101:6 ctxOutE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	*ctxO = b[0]
}

func flow_array_copy__ref() {rt.P("fixture.go:108:6 flow_array_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:116:6 ctxCallC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}

func ctrl_1__call() {rt.P("fixture.go:123:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:129:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:135:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}

func ctrl_1__closure() {rt.P("fixture.go:143:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:145:11 func-lit")
		a := [2]int{10, -5}
		b := a
		a[0] = ctxSrc
		return b[0]
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:159:17 ctxImplC.Run")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}

func ctrl_1__iface() {rt.P("fixture.go:166:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:175:22 ctxBoxC.Run")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	ctxB.f = b[0]
}

func ctrl_1__field() {rt.P("fixture.go:182:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:190:6 ctxElemC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return []int{b[0]}
}

func ctrl_1__elem() {rt.P("fixture.go:197:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:204:6 ctxOutC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	*ctxO = b[0]
}

func ctrl_1__ref() {rt.P("fixture.go:211:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_array_copy__call": flow_array_copy__call,
	"flow_array_copy__generic": flow_array_copy__generic,
	"flow_array_copy__closure": flow_array_copy__closure,
	"flow_array_copy__iface": flow_array_copy__iface,
	"flow_array_copy__field": flow_array_copy__field,
	"flow_array_copy__elem": flow_array_copy__elem,
	"flow_array_copy__ref": flow_array_copy__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
