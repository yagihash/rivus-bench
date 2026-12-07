package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__call() {rt.P("fixture.go:21:6 flow_step_elem__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_step_elem__generic() {rt.P("fixture.go:26:6 flow_step_elem__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:31:6 ctxGenE")
	ctxSrc := int(ctxP)
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__closure() {rt.P("fixture.go:40:6 flow_step_elem__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:42:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:56:17 ctxImplE.Run")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__iface() {rt.P("fixture.go:64:6 flow_step_elem__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_step_elem__field() {rt.P("fixture.go:72:6 flow_step_elem__field")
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

func flow_step_elem__elem() {rt.P("fixture.go:84:6 flow_step_elem__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:95:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_step_elem__ref() {rt.P("fixture.go:99:6 flow_step_elem__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:111:6 ctxCallC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__call() {rt.P("fixture.go:119:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:124:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:129:6 ctxGenC")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__closure() {rt.P("fixture.go:138:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:140:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:154:17 ctxImplC.Run")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__iface() {rt.P("fixture.go:162:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:170:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:182:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:193:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:197:6 ctrl_1__ref")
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
