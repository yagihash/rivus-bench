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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver__call() {rt.P("fixture.go:28:6 flow_generic_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_generic_receiver__generic() {rt.P("fixture.go:33:6 flow_generic_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:38:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver__closure() {rt.P("fixture.go:48:6 flow_generic_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		b := flowBoxT[int]{v: x}
		r := b.get()
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:65:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver__iface() {rt.P("fixture.go:74:6 flow_generic_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_generic_receiver__field() {rt.P("fixture.go:82:6 flow_generic_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver__elem() {rt.P("fixture.go:95:6 flow_generic_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:107:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_generic_receiver__ref() {rt.P("fixture.go:111:6 flow_generic_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:124:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:133:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:138:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:143:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:153:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:155:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		b := flowBoxT[int]{v: x}
		r := b.get()
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:170:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:179:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:187:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:200:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:212:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:216:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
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
