package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowIdent[T any](v T) T {rt.P("fixture.go:13:6 flowIdent")
	return v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:17:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__call() {rt.P("fixture.go:25:6 flow_generic_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_generic_call__generic() {rt.P("fixture.go:30:6 flow_generic_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__closure() {rt.P("fixture.go:44:6 flow_generic_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:46:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := flowIdent[int](x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:60:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__iface() {rt.P("fixture.go:68:6 flow_generic_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_generic_call__field() {rt.P("fixture.go:76:6 flow_generic_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__elem() {rt.P("fixture.go:88:6 flow_generic_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:99:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_generic_call__ref() {rt.P("fixture.go:103:6 flow_generic_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:115:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:123:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:128:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:133:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:142:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:144:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := flowIdent[int](x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:158:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:166:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:174:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:186:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:197:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:201:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_generic_call__call": flow_generic_call__call,
	"flow_generic_call__generic": flow_generic_call__generic,
	"flow_generic_call__closure": flow_generic_call__closure,
	"flow_generic_call__iface": flow_generic_call__iface,
	"flow_generic_call__field": flow_generic_call__field,
	"flow_generic_call__elem": flow_generic_call__elem,
	"flow_generic_call__ref": flow_generic_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
