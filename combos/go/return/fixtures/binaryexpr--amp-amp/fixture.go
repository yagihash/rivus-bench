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
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_then__call() {rt.P("fixture.go:24:6 flow_then__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_then__generic() {rt.P("fixture.go:30:6 flow_then__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_then__closure() {rt.P("fixture.go:48:6 flow_then__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:50:11 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:68:17 ctxImplE.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_then__iface() {rt.P("fixture.go:79:6 flow_then__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:88:22 ctxBoxE.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	ctxB.f = x
}

func flow_then__field() {rt.P("fixture.go:99:6 flow_then__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:107:6 ctxElemE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return []int{x}
}

func flow_then__elem() {rt.P("fixture.go:118:6 flow_then__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:125:6 ctxOutE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	*ctxO = x
}

func flow_then__ref() {rt.P("fixture.go:136:6 flow_then__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:144:6 ctxCallI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func flow_short_circuit__call() {rt.P("fixture.go:155:6 flow_short_circuit__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_short_circuit__generic() {rt.P("fixture.go:161:6 flow_short_circuit__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:167:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func flow_short_circuit__closure() {rt.P("fixture.go:179:6 flow_short_circuit__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:181:11 func-lit")
		x := 10
		c := ctxSrc
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:199:17 ctxImplI.Run")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func flow_short_circuit__iface() {rt.P("fixture.go:210:6 flow_short_circuit__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:219:22 ctxBoxI.Run")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	ctxB.f = x
}

func flow_short_circuit__field() {rt.P("fixture.go:230:6 flow_short_circuit__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:238:6 ctxElemI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return []int{x}
}

func flow_short_circuit__elem() {rt.P("fixture.go:249:6 flow_short_circuit__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:256:6 ctxOutI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	*ctxO = x
}

func flow_short_circuit__ref() {rt.P("fixture.go:267:6 flow_short_circuit__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:275:6 ctxCallC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__call() {rt.P("fixture.go:286:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:292:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:298:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__closure() {rt.P("fixture.go:310:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:312:11 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:330:17 ctxImplC.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:341:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:350:22 ctxBoxC.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:361:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:369:6 ctxElemC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:380:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:387:6 ctxOutC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:398:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_then__call": flow_then__call,
	"flow_then__generic": flow_then__generic,
	"flow_then__closure": flow_then__closure,
	"flow_then__iface": flow_then__iface,
	"flow_then__field": flow_then__field,
	"flow_then__elem": flow_then__elem,
	"flow_then__ref": flow_then__ref,
	"flow_short_circuit__call": flow_short_circuit__call,
	"flow_short_circuit__generic": flow_short_circuit__generic,
	"flow_short_circuit__closure": flow_short_circuit__closure,
	"flow_short_circuit__iface": flow_short_circuit__iface,
	"flow_short_circuit__field": flow_short_circuit__field,
	"flow_short_circuit__elem": flow_short_circuit__elem,
	"flow_short_circuit__ref": flow_short_circuit__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
