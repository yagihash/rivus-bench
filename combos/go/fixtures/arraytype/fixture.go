package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/arraytype/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__call() {rt.P("fixture.go:21:6 flow_array_copy__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_array_copy__generic() {rt.P("fixture.go:26:6 flow_array_copy__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:31:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__file() {rt.P("fixture.go:39:6 flow_array_copy__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_array_copy__pkg() {rt.P("fixture.go:44:6 flow_array_copy__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_array_copy__closure() {rt.P("fixture.go:49:6 flow_array_copy__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:51:11 func-lit")
		a := [2]int{ctxSrc, -5}
		b := a
		a[0] = 20
		sink(b[0])
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:64:17 ctxImplE.Run")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__iface() {rt.P("fixture.go:71:6 flow_array_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_array_copy__field() {rt.P("fixture.go:79:6 flow_array_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func flow_array_copy__elem() {rt.P("fixture.go:90:6 flow_array_copy__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:100:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_array_copy__ref() {rt.P("fixture.go:104:6 flow_array_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	sink(b[0])
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:115:6 ctxCallC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__call() {rt.P("fixture.go:122:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:127:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:132:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__file() {rt.P("fixture.go:140:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:145:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:150:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:152:11 func-lit")
		a := [2]int{10, -5}
		b := a
		a[0] = ctxSrc
		sink(b[0])
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:165:17 ctxImplC.Run")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__iface() {rt.P("fixture.go:172:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:180:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctrl_1__elem() {rt.P("fixture.go:191:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	sink(b[0])
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:201:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:205:6 ctrl_1__ref")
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
	"flow_array_copy__file": flow_array_copy__file,
	"flow_array_copy__pkg": flow_array_copy__pkg,
	"flow_array_copy__closure": flow_array_copy__closure,
	"flow_array_copy__iface": flow_array_copy__iface,
	"flow_array_copy__field": flow_array_copy__field,
	"flow_array_copy__elem": flow_array_copy__elem,
	"flow_array_copy__ref": flow_array_copy__ref,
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
