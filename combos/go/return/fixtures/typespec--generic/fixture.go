package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBoxT[T any] struct{ v T }

func (b flowBoxT[T]) get() T {rt.P("fixture.go:15:22 flowBoxT.get")
	return b.v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func flow_generic_receiver__call() {rt.P("fixture.go:28:6 flow_generic_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_generic_receiver__generic() {rt.P("fixture.go:34:6 flow_generic_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func flow_generic_receiver__closure() {rt.P("fixture.go:50:6 flow_generic_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:52:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		b := flowBoxT[int]{v: x}
		r := b.get()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:68:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func flow_generic_receiver__iface() {rt.P("fixture.go:77:6 flow_generic_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:86:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	ctxB.f = r
}

func flow_generic_receiver__field() {rt.P("fixture.go:95:6 flow_generic_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:103:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return []int{r}
}

func flow_generic_receiver__elem() {rt.P("fixture.go:112:6 flow_generic_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:119:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	*ctxO = r
}

func flow_generic_receiver__ref() {rt.P("fixture.go:128:6 flow_generic_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:136:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:145:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:151:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:157:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:167:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:169:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		b := flowBoxT[int]{v: x}
		r := b.get()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:185:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:194:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:203:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:212:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:220:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:229:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:236:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:245:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_generic_receiver__call": flow_generic_receiver__call,
	"flow_generic_receiver__generic": flow_generic_receiver__generic,
	"flow_generic_receiver__closure": flow_generic_receiver__closure,
	"flow_generic_receiver__iface": flow_generic_receiver__iface,
	"flow_generic_receiver__field": flow_generic_receiver__field,
	"flow_generic_receiver__elem": flow_generic_receiver__elem,
	"flow_generic_receiver__ref": flow_generic_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
