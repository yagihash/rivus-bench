package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/incdecstmt--map/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__call() {rt.P("fixture.go:22:6 flow_step_elem__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_step_elem__generic() {rt.P("fixture.go:27:6 flow_step_elem__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:32:6 ctxGenE")
	ctxSrc := int(ctxP)
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__file() {rt.P("fixture.go:41:6 flow_step_elem__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_step_elem__pkg() {rt.P("fixture.go:46:6 flow_step_elem__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_step_elem__closure() {rt.P("fixture.go:51:6 flow_step_elem__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:53:11 func-lit")
		m := map[int]int{0: ctxSrc}
		y := 20
		_ = y
		m[0]++
		sink(m[0])
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:67:17 ctxImplE.Run")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__iface() {rt.P("fixture.go:75:6 flow_step_elem__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_step_elem__field() {rt.P("fixture.go:83:6 flow_step_elem__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__elem() {rt.P("fixture.go:95:6 flow_step_elem__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:106:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_step_elem__ref() {rt.P("fixture.go:110:6 flow_step_elem__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:122:6 ctxCallC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__call() {rt.P("fixture.go:130:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:135:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:140:6 ctxGenC")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__file() {rt.P("fixture.go:149:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:154:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:159:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:161:11 func-lit")
		m := map[int]int{0: 10}
		y := ctxSrc
		_ = y
		m[0]++
		sink(m[0])
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:175:17 ctxImplC.Run")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__iface() {rt.P("fixture.go:183:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:191:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__elem() {rt.P("fixture.go:203:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:214:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:218:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

var flowVariants = map[string]func(){
	"flow_step_elem__call": flow_step_elem__call,
	"flow_step_elem__generic": flow_step_elem__generic,
	"flow_step_elem__file": flow_step_elem__file,
	"flow_step_elem__pkg": flow_step_elem__pkg,
	"flow_step_elem__closure": flow_step_elem__closure,
	"flow_step_elem__iface": flow_step_elem__iface,
	"flow_step_elem__field": flow_step_elem__field,
	"flow_step_elem__elem": flow_step_elem__elem,
	"flow_step_elem__ref": flow_step_elem__ref,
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
