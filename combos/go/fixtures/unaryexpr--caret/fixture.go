package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	sink(r)
}

func flow_operand__call() {rt.P("fixture.go:21:6 flow_operand__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_operand__generic() {rt.P("fixture.go:26:6 flow_operand__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:31:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	sink(r)
}

func flow_operand__closure() {rt.P("fixture.go:40:6 flow_operand__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:42:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := ^x
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:56:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	sink(r)
}

func flow_operand__iface() {rt.P("fixture.go:64:6 flow_operand__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_operand__field() {rt.P("fixture.go:72:6 flow_operand__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	sink(r)
}

func flow_operand__elem() {rt.P("fixture.go:84:6 flow_operand__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:95:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_operand__ref() {rt.P("fixture.go:99:6 flow_operand__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:111:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	sink(r)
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
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:138:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:140:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := ^x
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:154:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	sink(r)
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
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:182:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:193:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:197:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_operand__call": flow_operand__call,
	"flow_operand__generic": flow_operand__generic,
	"flow_operand__closure": flow_operand__closure,
	"flow_operand__iface": flow_operand__iface,
	"flow_operand__field": flow_operand__field,
	"flow_operand__elem": flow_operand__elem,
	"flow_operand__ref": flow_operand__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
