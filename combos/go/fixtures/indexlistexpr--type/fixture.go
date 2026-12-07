package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/indexlistexpr--type/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPair[K, V any] struct {
	k K
	v V
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field__call() {rt.P("fixture.go:27:6 flow_generic_field__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_generic_field__generic() {rt.P("fixture.go:32:6 flow_generic_field__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field__file() {rt.P("fixture.go:46:6 flow_generic_field__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_generic_field__pkg() {rt.P("fixture.go:51:6 flow_generic_field__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_generic_field__closure() {rt.P("fixture.go:56:6 flow_generic_field__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:58:11 func-lit")
		x := ctxSrc
		y := 20
		p := flowPair[int, int]{k: y, v: x}
		r := p.v
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:72:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field__iface() {rt.P("fixture.go:80:6 flow_generic_field__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_generic_field__field() {rt.P("fixture.go:88:6 flow_generic_field__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field__elem() {rt.P("fixture.go:100:6 flow_generic_field__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:111:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_generic_field__ref() {rt.P("fixture.go:115:6 flow_generic_field__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:127:6 ctxCallC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:135:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:140:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:145:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:154:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:159:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:164:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:166:11 func-lit")
		x := 10
		y := ctxSrc
		p := flowPair[int, int]{k: y, v: x}
		r := p.v
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:180:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:188:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:196:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:208:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:219:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:223:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_generic_field__call": flow_generic_field__call,
	"flow_generic_field__generic": flow_generic_field__generic,
	"flow_generic_field__file": flow_generic_field__file,
	"flow_generic_field__pkg": flow_generic_field__pkg,
	"flow_generic_field__closure": flow_generic_field__closure,
	"flow_generic_field__iface": flow_generic_field__iface,
	"flow_generic_field__field": flow_generic_field__field,
	"flow_generic_field__elem": flow_generic_field__elem,
	"flow_generic_field__ref": flow_generic_field__ref,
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
