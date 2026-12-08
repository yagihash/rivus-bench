package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	return r
}

func flow_delete_rest__call() {rt.P("fixture.go:20:6 flow_delete_rest__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_delete_rest__generic() {rt.P("fixture.go:26:6 flow_delete_rest__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:32:6 ctxGenE")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	return r
}

func flow_delete_rest__closure() {rt.P("fixture.go:40:6 flow_delete_rest__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:42:11 func-lit")
		m := map[int]int{0: 10, 1: ctxSrc}
		delete(m, 0)
		r := m[0] + m[1]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:56:17 ctxImplE.Run")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	return r
}

func flow_delete_rest__iface() {rt.P("fixture.go:63:6 flow_delete_rest__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:72:22 ctxBoxE.Run")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	ctxB.f = r
}

func flow_delete_rest__field() {rt.P("fixture.go:79:6 flow_delete_rest__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:87:6 ctxElemE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	return []int{r}
}

func flow_delete_rest__elem() {rt.P("fixture.go:94:6 flow_delete_rest__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:101:6 ctxOutE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	*ctxO = r
}

func flow_delete_rest__ref() {rt.P("fixture.go:108:6 flow_delete_rest__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:116:6 ctxCallC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	return r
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
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:143:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:145:11 func-lit")
		m := map[int]int{0: ctxSrc, 1: 20}
		delete(m, 0)
		r := m[0] + m[1]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:159:17 ctxImplC.Run")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:166:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:175:22 ctxBoxC.Run")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:182:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:190:6 ctxElemC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:197:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:204:6 ctxOutC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:211:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_delete_rest__call": flow_delete_rest__call,
	"flow_delete_rest__generic": flow_delete_rest__generic,
	"flow_delete_rest__closure": flow_delete_rest__closure,
	"flow_delete_rest__iface": flow_delete_rest__iface,
	"flow_delete_rest__field": flow_delete_rest__field,
	"flow_delete_rest__elem": flow_delete_rest__elem,
	"flow_delete_rest__ref": flow_delete_rest__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
