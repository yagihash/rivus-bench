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

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:235:6 ctxCallSE")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func flow_generic_field_string__call() {rt.P("fixture.go:243:6 flow_generic_field_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_generic_field_string__generic() {rt.P("fixture.go:248:6 flow_generic_field_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:253:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func flow_generic_field_string__file() {rt.P("fixture.go:262:6 flow_generic_field_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_generic_field_string__pkg() {rt.P("fixture.go:267:6 flow_generic_field_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_generic_field_string__closure() {rt.P("fixture.go:272:6 flow_generic_field_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:274:11 func-lit")
		x := ctxSrc
		y := "c20"
		p := flowPair[string, string]{k: y, v: x}
		r := p.v
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:288:18 ctxImplSE.Run")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func flow_generic_field_string__iface() {rt.P("fixture.go:296:6 flow_generic_field_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_generic_field_string__field() {rt.P("fixture.go:304:6 flow_generic_field_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func flow_generic_field_string__elem() {rt.P("fixture.go:316:6 flow_generic_field_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:327:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_generic_field_string__ref() {rt.P("fixture.go:331:6 flow_generic_field_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:343:6 ctxCallSC")
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:351:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:356:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:361:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:370:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:375:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:380:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:382:11 func-lit")
		x := "c10"
		y := ctxSrc
		p := flowPair[string, string]{k: y, v: x}
		r := p.v
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:396:18 ctxImplSC.Run")
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:404:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:412:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:424:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:435:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:439:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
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
	"flow_generic_field_string__call": flow_generic_field_string__call,
	"flow_generic_field_string__generic": flow_generic_field_string__generic,
	"flow_generic_field_string__file": flow_generic_field_string__file,
	"flow_generic_field_string__pkg": flow_generic_field_string__pkg,
	"flow_generic_field_string__closure": flow_generic_field_string__closure,
	"flow_generic_field_string__iface": flow_generic_field_string__iface,
	"flow_generic_field_string__field": flow_generic_field_string__field,
	"flow_generic_field_string__elem": flow_generic_field_string__elem,
	"flow_generic_field_string__ref": flow_generic_field_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
