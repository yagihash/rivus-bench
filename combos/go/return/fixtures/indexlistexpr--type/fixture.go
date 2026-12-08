package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/indexlistexpr--type/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPair[K, V any] struct {
	k K
	v V
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func flow_generic_field__call() {rt.P("fixture.go:27:6 flow_generic_field__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_generic_field__generic() {rt.P("fixture.go:33:6 flow_generic_field__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func flow_generic_field__file() {rt.P("fixture.go:48:6 flow_generic_field__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_generic_field__pkg() {rt.P("fixture.go:54:6 flow_generic_field__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_generic_field__closure() {rt.P("fixture.go:60:6 flow_generic_field__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:62:11 func-lit")
		x := ctxSrc
		y := 20
		p := flowPair[int, int]{k: y, v: x}
		r := p.v
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:77:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func flow_generic_field__iface() {rt.P("fixture.go:85:6 flow_generic_field__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:94:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	ctxB.f = r
}

func flow_generic_field__field() {rt.P("fixture.go:102:6 flow_generic_field__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:110:6 ctxElemE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return []int{r}
}

func flow_generic_field__elem() {rt.P("fixture.go:118:6 flow_generic_field__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:125:6 ctxOutE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	*ctxO = r
}

func flow_generic_field__ref() {rt.P("fixture.go:133:6 flow_generic_field__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:141:6 ctxCallC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func ctrl_1__call() {rt.P("fixture.go:149:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:155:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:161:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func ctrl_1__file() {rt.P("fixture.go:170:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:176:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:182:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:184:11 func-lit")
		x := 10
		y := ctxSrc
		p := flowPair[int, int]{k: y, v: x}
		r := p.v
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:199:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:207:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:216:22 ctxBoxC.Run")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:224:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:232:6 ctxElemC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:240:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:247:6 ctxOutC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:255:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
