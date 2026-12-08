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

type flowTflow_convert_string__call string

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:278:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__call(x)
	y := string(r)
	sinkString(y)
}

func flow_convert_string__call() {rt.P("fixture.go:287:6 flow_convert_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowTflow_convert_string__generic string

func flow_convert_string__generic() {rt.P("fixture.go:294:6 flow_convert_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:299:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__generic(x)
	y := string(r)
	sinkString(y)
}

type flowTflow_convert_string__file string

func flow_convert_string__file() {rt.P("fixture.go:311:6 flow_convert_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_convert_string__pkg() {rt.P("fixture.go:316:6 flow_convert_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowTflow_convert_string__closure string

func flow_convert_string__closure() {rt.P("fixture.go:323:6 flow_convert_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:325:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		r := flowTflow_convert_string__closure(x)
		y := string(r)
		sinkString(y)
	}
	ctxCl()
}

type flowTflow_convert_string__iface string

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:342:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__iface(x)
	y := string(r)
	sinkString(y)
}

func flow_convert_string__iface() {rt.P("fixture.go:351:6 flow_convert_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowTflow_convert_string__field string

type ctxBoxSE struct{ f string }

func flow_convert_string__field() {rt.P("fixture.go:361:6 flow_convert_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__field(x)
	y := string(r)
	sinkString(y)
}

type flowTflow_convert_string__elem string

func flow_convert_string__elem() {rt.P("fixture.go:376:6 flow_convert_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__elem(x)
	y := string(r)
	sinkString(y)
}

type flowTflow_convert_string__ref string

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:390:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_convert_string__ref() {rt.P("fixture.go:394:6 flow_convert_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__ref(x)
	y := string(r)
	sinkString(y)
}

type flowTctrl_2__call string

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:409:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__call(x)
	y := string(r)
	sinkString(y)
}

func ctrl_2__call() {rt.P("fixture.go:418:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowTctrl_2__generic string

func ctrl_2__generic() {rt.P("fixture.go:425:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:430:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__generic(x)
	y := string(r)
	sinkString(y)
}

type flowTctrl_2__file string

func ctrl_2__file() {rt.P("fixture.go:442:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:447:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowTctrl_2__closure string

func ctrl_2__closure() {rt.P("fixture.go:454:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:456:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		r := flowTctrl_2__closure(x)
		y := string(r)
		sinkString(y)
	}
	ctxCl()
}

type flowTctrl_2__iface string

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:473:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__iface(x)
	y := string(r)
	sinkString(y)
}

func ctrl_2__iface() {rt.P("fixture.go:482:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowTctrl_2__field string

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:492:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__field(x)
	y := string(r)
	sinkString(y)
}

type flowTctrl_2__elem string

func ctrl_2__elem() {rt.P("fixture.go:507:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__elem(x)
	y := string(r)
	sinkString(y)
}

type flowTctrl_2__ref string

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:521:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:525:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__ref(x)
	y := string(r)
	sinkString(y)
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
	"flow_convert_string__call": flow_convert_string__call,
	"flow_convert_string__generic": flow_convert_string__generic,
	"flow_convert_string__file": flow_convert_string__file,
	"flow_convert_string__pkg": flow_convert_string__pkg,
	"flow_convert_string__closure": flow_convert_string__closure,
	"flow_convert_string__iface": flow_convert_string__iface,
	"flow_convert_string__field": flow_convert_string__field,
	"flow_convert_string__elem": flow_convert_string__elem,
	"flow_convert_string__ref": flow_convert_string__ref,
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
