package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/incdecstmt--deref/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__call() {rt.P("fixture.go:23:6 flow_step_deref__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_step_deref__generic() {rt.P("fixture.go:28:6 flow_step_deref__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__file() {rt.P("fixture.go:43:6 flow_step_deref__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_step_deref__pkg() {rt.P("fixture.go:48:6 flow_step_deref__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_step_deref__closure() {rt.P("fixture.go:53:6 flow_step_deref__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:55:11 func-lit")
		x := ctxSrc
		y := 20
		_ = y
		p := &x
		(*p)++
		sink(x)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:70:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__iface() {rt.P("fixture.go:79:6 flow_step_deref__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_step_deref__field() {rt.P("fixture.go:87:6 flow_step_deref__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__elem() {rt.P("fixture.go:100:6 flow_step_deref__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:112:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_step_deref__ref() {rt.P("fixture.go:116:6 flow_step_deref__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:129:6 ctxCallC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:138:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:143:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:148:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__file() {rt.P("fixture.go:158:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:163:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:168:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:170:11 func-lit")
		x := 10
		y := ctxSrc
		_ = y
		p := &x
		(*p)++
		sink(x)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:185:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:194:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:202:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:215:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:227:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:231:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_step_deref__call": flow_step_deref__call,
	"flow_step_deref__generic": flow_step_deref__generic,
	"flow_step_deref__file": flow_step_deref__file,
	"flow_step_deref__pkg": flow_step_deref__pkg,
	"flow_step_deref__closure": flow_step_deref__closure,
	"flow_step_deref__iface": flow_step_deref__iface,
	"flow_step_deref__field": flow_step_deref__field,
	"flow_step_deref__elem": flow_step_deref__elem,
	"flow_step_deref__ref": flow_step_deref__ref,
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
