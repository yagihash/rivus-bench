package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	return r
}

func flow_amp_alias__call() {rt.P("fixture.go:21:6 flow_amp_alias__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_amp_alias__generic() {rt.P("fixture.go:27:6 flow_amp_alias__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	return r
}

func flow_amp_alias__closure() {rt.P("fixture.go:42:6 flow_amp_alias__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:44:11 func-lit")
		x := 10
		p := &x
		x = ctxSrc
		r := *p
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:59:17 ctxImplE.Run")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	return r
}

func flow_amp_alias__iface() {rt.P("fixture.go:67:6 flow_amp_alias__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:76:22 ctxBoxE.Run")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	ctxB.f = r
}

func flow_amp_alias__field() {rt.P("fixture.go:84:6 flow_amp_alias__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:92:6 ctxElemE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	return []int{r}
}

func flow_amp_alias__elem() {rt.P("fixture.go:100:6 flow_amp_alias__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:107:6 ctxOutE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	*ctxO = r
}

func flow_amp_alias__ref() {rt.P("fixture.go:115:6 flow_amp_alias__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:123:6 ctxCallC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	return r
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
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:152:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:154:11 func-lit")
		x := ctxSrc
		p := &x
		x = 20
		r := *p
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:169:17 ctxImplC.Run")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:177:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:186:22 ctxBoxC.Run")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:194:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:202:6 ctxElemC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:210:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:217:6 ctxOutC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:225:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_amp_alias__call": flow_amp_alias__call,
	"flow_amp_alias__generic": flow_amp_alias__generic,
	"flow_amp_alias__closure": flow_amp_alias__closure,
	"flow_amp_alias__iface": flow_amp_alias__iface,
	"flow_amp_alias__field": flow_amp_alias__field,
	"flow_amp_alias__elem": flow_amp_alias__elem,
	"flow_amp_alias__ref": flow_amp_alias__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
