package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__call() {rt.P("fixture.go:20:6 flow_array_copy__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_array_copy__generic() {rt.P("fixture.go:25:6 flow_array_copy__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:30:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__closure() {rt.P("fixture.go:38:6 flow_array_copy__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:40:11 func-lit")
		a := [2]int{ctxSrc, -5}
		b := a
		a[0] = 20
		sink(b[0])
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:53:17 ctxImplE.Run")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__iface() {rt.P("fixture.go:60:6 flow_array_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_array_copy__field() {rt.P("fixture.go:68:6 flow_array_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__elem() {rt.P("fixture.go:79:6 flow_array_copy__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:89:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_array_copy__ref() {rt.P("fixture.go:93:6 flow_array_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:104:6 ctxCallC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__call() {rt.P("fixture.go:111:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:116:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:121:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__closure() {rt.P("fixture.go:129:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:131:11 func-lit")
		a := [2]int{10, -5}
		b := a
		a[0] = ctxSrc
		sink(b[0])
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:144:17 ctxImplC.Run")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__iface() {rt.P("fixture.go:151:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:159:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__elem() {rt.P("fixture.go:170:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:180:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:184:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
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
