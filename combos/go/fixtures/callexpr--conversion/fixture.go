package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--conversion/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowTflow_convert__call int

func ctxCallE(ctxSrc int) {rt.P("fixture.go:16:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__call(x)
	y := int(r)
	sink(y)
}

func flow_convert__call() {rt.P("fixture.go:25:6 flow_convert__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowTflow_convert__generic int

func flow_convert__generic() {rt.P("fixture.go:32:6 flow_convert__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__generic(x)
	y := int(r)
	sink(y)
}

type flowTflow_convert__file int

func flow_convert__file() {rt.P("fixture.go:49:6 flow_convert__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_convert__pkg() {rt.P("fixture.go:54:6 flow_convert__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowTflow_convert__closure int

func flow_convert__closure() {rt.P("fixture.go:61:6 flow_convert__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:63:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := flowTflow_convert__closure(x)
		y := int(r)
		sink(y)
	}
	ctxCl()
}

type flowTflow_convert__iface int

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:80:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__iface(x)
	y := int(r)
	sink(y)
}

func flow_convert__iface() {rt.P("fixture.go:89:6 flow_convert__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowTflow_convert__field int

type ctxBoxE struct{ f int }

func flow_convert__field() {rt.P("fixture.go:99:6 flow_convert__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__field(x)
	y := int(r)
	sink(y)
}

type flowTflow_convert__elem int

func flow_convert__elem() {rt.P("fixture.go:114:6 flow_convert__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__elem(x)
	y := int(r)
	sink(y)
}

type flowTflow_convert__ref int

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:128:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_convert__ref() {rt.P("fixture.go:132:6 flow_convert__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__ref(x)
	y := int(r)
	sink(y)
}

type flowTctrl_1__call int

func ctxCallC(ctxSrc int) {rt.P("fixture.go:147:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__call(x)
	y := int(r)
	sink(y)
}

func ctrl_1__call() {rt.P("fixture.go:156:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowTctrl_1__generic int

func ctrl_1__generic() {rt.P("fixture.go:163:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:168:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__generic(x)
	y := int(r)
	sink(y)
}

type flowTctrl_1__file int

func ctrl_1__file() {rt.P("fixture.go:180:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:185:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowTctrl_1__closure int

func ctrl_1__closure() {rt.P("fixture.go:192:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:194:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := flowTctrl_1__closure(x)
		y := int(r)
		sink(y)
	}
	ctxCl()
}

type flowTctrl_1__iface int

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:211:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__iface(x)
	y := int(r)
	sink(y)
}

func ctrl_1__iface() {rt.P("fixture.go:220:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowTctrl_1__field int

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:230:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__field(x)
	y := int(r)
	sink(y)
}

type flowTctrl_1__elem int

func ctrl_1__elem() {rt.P("fixture.go:245:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__elem(x)
	y := int(r)
	sink(y)
}

type flowTctrl_1__ref int

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:259:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:263:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__ref(x)
	y := int(r)
	sink(y)
}

var flowVariants = map[string]func(){
	"flow_convert__call": flow_convert__call,
	"flow_convert__generic": flow_convert__generic,
	"flow_convert__file": flow_convert__file,
	"flow_convert__pkg": flow_convert__pkg,
	"flow_convert__closure": flow_convert__closure,
	"flow_convert__iface": flow_convert__iface,
	"flow_convert__field": flow_convert__field,
	"flow_convert__elem": flow_convert__elem,
	"flow_convert__ref": flow_convert__ref,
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
