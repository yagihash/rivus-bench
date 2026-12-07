package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/indexexpr--generic-func/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowIdent[T any](v T) T {rt.P("fixture.go:14:6 flowIdent")
	return v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__call() {rt.P("fixture.go:26:6 flow_generic_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_generic_call__generic() {rt.P("fixture.go:31:6 flow_generic_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__file() {rt.P("fixture.go:45:6 flow_generic_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_generic_call__pkg() {rt.P("fixture.go:50:6 flow_generic_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_generic_call__closure() {rt.P("fixture.go:55:6 flow_generic_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:57:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:71:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__iface() {rt.P("fixture.go:79:6 flow_generic_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_generic_call__field() {rt.P("fixture.go:87:6 flow_generic_call__field")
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

func flow_generic_call__elem() {rt.P("fixture.go:99:6 flow_generic_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:110:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_generic_call__ref() {rt.P("fixture.go:114:6 flow_generic_call__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:126:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:134:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:139:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:144:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:153:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:158:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:163:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:165:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:179:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:187:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:195:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:207:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:218:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:222:6 ctrl_1__ref")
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
	"flow_generic_call__file": flow_generic_call__file,
	"flow_generic_call__pkg": flow_generic_call__pkg,
	"flow_generic_call__closure": flow_generic_call__closure,
	"flow_generic_call__iface": flow_generic_call__iface,
	"flow_generic_call__field": flow_generic_call__field,
	"flow_generic_call__elem": flow_generic_call__elem,
	"flow_generic_call__ref": flow_generic_call__ref,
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
