package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/typespec--defined/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum_flow_defined_receiver__call int

func (n flowNum_flow_defined_receiver__call) val() int {rt.P("fixture.go:16:46 flowNum_flow_defined_receiver__call.val")
	return int(n)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__call(x)
	r := n.val()
	return r
}

func flow_defined_receiver__call() {rt.P("fixture.go:29:6 flow_defined_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowNum_flow_defined_receiver__generic int

func (n flowNum_flow_defined_receiver__generic) val() int {rt.P("fixture.go:37:49 flowNum_flow_defined_receiver__generic.val")
	return int(n)
}

func flow_defined_receiver__generic() {rt.P("fixture.go:41:6 flow_defined_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__generic(x)
	r := n.val()
	return r
}

type flowNum_flow_defined_receiver__file int

func (n flowNum_flow_defined_receiver__file) val() int {rt.P("fixture.go:59:46 flowNum_flow_defined_receiver__file.val")
	return int(n)
}

func flow_defined_receiver__file() {rt.P("fixture.go:63:6 flow_defined_receiver__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_defined_receiver__pkg() {rt.P("fixture.go:69:6 flow_defined_receiver__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowNum_flow_defined_receiver__closure int

func (n flowNum_flow_defined_receiver__closure) val() int {rt.P("fixture.go:77:49 flowNum_flow_defined_receiver__closure.val")
	return int(n)
}

func flow_defined_receiver__closure() {rt.P("fixture.go:81:6 flow_defined_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:83:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		n := flowNum_flow_defined_receiver__closure(x)
		r := n.val()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowNum_flow_defined_receiver__iface int

func (n flowNum_flow_defined_receiver__iface) val() int {rt.P("fixture.go:97:47 flowNum_flow_defined_receiver__iface.val")
	return int(n)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:105:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__iface(x)
	r := n.val()
	return r
}

func flow_defined_receiver__iface() {rt.P("fixture.go:114:6 flow_defined_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowNum_flow_defined_receiver__field int

func (n flowNum_flow_defined_receiver__field) val() int {rt.P("fixture.go:123:47 flowNum_flow_defined_receiver__field.val")
	return int(n)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:129:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__field(x)
	r := n.val()
	ctxB.f = r
}

func flow_defined_receiver__field() {rt.P("fixture.go:138:6 flow_defined_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowNum_flow_defined_receiver__elem int

func (n flowNum_flow_defined_receiver__elem) val() int {rt.P("fixture.go:148:46 flowNum_flow_defined_receiver__elem.val")
	return int(n)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:152:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__elem(x)
	r := n.val()
	return []int{r}
}

func flow_defined_receiver__elem() {rt.P("fixture.go:161:6 flow_defined_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowNum_flow_defined_receiver__ref int

func (n flowNum_flow_defined_receiver__ref) val() int {rt.P("fixture.go:170:45 flowNum_flow_defined_receiver__ref.val")
	return int(n)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:174:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__ref(x)
	r := n.val()
	*ctxO = r
}

func flow_defined_receiver__ref() {rt.P("fixture.go:183:6 flow_defined_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowNum_ctrl_1__call int

func (n flowNum_ctrl_1__call) val() int {rt.P("fixture.go:193:31 flowNum_ctrl_1__call.val")
	return int(n)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:197:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__call(x)
	r := n.val()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:206:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowNum_ctrl_1__generic int

func (n flowNum_ctrl_1__generic) val() int {rt.P("fixture.go:214:34 flowNum_ctrl_1__generic.val")
	return int(n)
}

func ctrl_1__generic() {rt.P("fixture.go:218:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:224:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__generic(x)
	r := n.val()
	return r
}

type flowNum_ctrl_1__file int

func (n flowNum_ctrl_1__file) val() int {rt.P("fixture.go:236:31 flowNum_ctrl_1__file.val")
	return int(n)
}

func ctrl_1__file() {rt.P("fixture.go:240:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:246:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowNum_ctrl_1__closure int

func (n flowNum_ctrl_1__closure) val() int {rt.P("fixture.go:254:34 flowNum_ctrl_1__closure.val")
	return int(n)
}

func ctrl_1__closure() {rt.P("fixture.go:258:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:260:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		n := flowNum_ctrl_1__closure(x)
		r := n.val()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowNum_ctrl_1__iface int

func (n flowNum_ctrl_1__iface) val() int {rt.P("fixture.go:274:32 flowNum_ctrl_1__iface.val")
	return int(n)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:282:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__iface(x)
	r := n.val()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:291:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowNum_ctrl_1__field int

func (n flowNum_ctrl_1__field) val() int {rt.P("fixture.go:300:32 flowNum_ctrl_1__field.val")
	return int(n)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:306:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__field(x)
	r := n.val()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:315:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowNum_ctrl_1__elem int

func (n flowNum_ctrl_1__elem) val() int {rt.P("fixture.go:325:31 flowNum_ctrl_1__elem.val")
	return int(n)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:329:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__elem(x)
	r := n.val()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:338:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowNum_ctrl_1__ref int

func (n flowNum_ctrl_1__ref) val() int {rt.P("fixture.go:347:30 flowNum_ctrl_1__ref.val")
	return int(n)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:351:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__ref(x)
	r := n.val()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:360:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_defined_receiver__call": flow_defined_receiver__call,
	"flow_defined_receiver__generic": flow_defined_receiver__generic,
	"flow_defined_receiver__file": flow_defined_receiver__file,
	"flow_defined_receiver__pkg": flow_defined_receiver__pkg,
	"flow_defined_receiver__closure": flow_defined_receiver__closure,
	"flow_defined_receiver__iface": flow_defined_receiver__iface,
	"flow_defined_receiver__field": flow_defined_receiver__field,
	"flow_defined_receiver__elem": flow_defined_receiver__elem,
	"flow_defined_receiver__ref": flow_defined_receiver__ref,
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
