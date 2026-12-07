package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/typespec--defined/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum_flow_defined_receiver__call int

func (n flowNum_flow_defined_receiver__call) val() int {rt.P("fixture.go:16:46 flowNum_flow_defined_receiver__call.val")
	return int(n)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__call(x)
	r := n.val()
	sink(r)
}

func flow_defined_receiver__call() {rt.P("fixture.go:29:6 flow_defined_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowNum_flow_defined_receiver__generic int

func (n flowNum_flow_defined_receiver__generic) val() int {rt.P("fixture.go:36:49 flowNum_flow_defined_receiver__generic.val")
	return int(n)
}

func flow_defined_receiver__generic() {rt.P("fixture.go:40:6 flow_defined_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__generic(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver__file int

func (n flowNum_flow_defined_receiver__file) val() int {rt.P("fixture.go:57:46 flowNum_flow_defined_receiver__file.val")
	return int(n)
}

func flow_defined_receiver__file() {rt.P("fixture.go:61:6 flow_defined_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_defined_receiver__pkg() {rt.P("fixture.go:66:6 flow_defined_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowNum_flow_defined_receiver__closure int

func (n flowNum_flow_defined_receiver__closure) val() int {rt.P("fixture.go:73:49 flowNum_flow_defined_receiver__closure.val")
	return int(n)
}

func flow_defined_receiver__closure() {rt.P("fixture.go:77:6 flow_defined_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:79:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		n := flowNum_flow_defined_receiver__closure(x)
		r := n.val()
		sink(r)
	}
	ctxCl()
}

type flowNum_flow_defined_receiver__iface int

func (n flowNum_flow_defined_receiver__iface) val() int {rt.P("fixture.go:92:47 flowNum_flow_defined_receiver__iface.val")
	return int(n)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:100:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__iface(x)
	r := n.val()
	sink(r)
}

func flow_defined_receiver__iface() {rt.P("fixture.go:109:6 flow_defined_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowNum_flow_defined_receiver__field int

func (n flowNum_flow_defined_receiver__field) val() int {rt.P("fixture.go:117:47 flowNum_flow_defined_receiver__field.val")
	return int(n)
}

type ctxBoxE struct{ f int }

func flow_defined_receiver__field() {rt.P("fixture.go:123:6 flow_defined_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__field(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver__elem int

func (n flowNum_flow_defined_receiver__elem) val() int {rt.P("fixture.go:138:46 flowNum_flow_defined_receiver__elem.val")
	return int(n)
}

func flow_defined_receiver__elem() {rt.P("fixture.go:142:6 flow_defined_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__elem(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver__ref int

func (n flowNum_flow_defined_receiver__ref) val() int {rt.P("fixture.go:156:45 flowNum_flow_defined_receiver__ref.val")
	return int(n)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:160:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defined_receiver__ref() {rt.P("fixture.go:164:6 flow_defined_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__ref(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_1__call int

func (n flowNum_ctrl_1__call) val() int {rt.P("fixture.go:179:31 flowNum_ctrl_1__call.val")
	return int(n)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:183:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__call(x)
	r := n.val()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:192:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowNum_ctrl_1__generic int

func (n flowNum_ctrl_1__generic) val() int {rt.P("fixture.go:199:34 flowNum_ctrl_1__generic.val")
	return int(n)
}

func ctrl_1__generic() {rt.P("fixture.go:203:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:208:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__generic(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_1__file int

func (n flowNum_ctrl_1__file) val() int {rt.P("fixture.go:220:31 flowNum_ctrl_1__file.val")
	return int(n)
}

func ctrl_1__file() {rt.P("fixture.go:224:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:229:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowNum_ctrl_1__closure int

func (n flowNum_ctrl_1__closure) val() int {rt.P("fixture.go:236:34 flowNum_ctrl_1__closure.val")
	return int(n)
}

func ctrl_1__closure() {rt.P("fixture.go:240:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:242:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		n := flowNum_ctrl_1__closure(x)
		r := n.val()
		sink(r)
	}
	ctxCl()
}

type flowNum_ctrl_1__iface int

func (n flowNum_ctrl_1__iface) val() int {rt.P("fixture.go:255:32 flowNum_ctrl_1__iface.val")
	return int(n)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:263:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__iface(x)
	r := n.val()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowNum_ctrl_1__field int

func (n flowNum_ctrl_1__field) val() int {rt.P("fixture.go:280:32 flowNum_ctrl_1__field.val")
	return int(n)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:286:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__field(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_1__elem int

func (n flowNum_ctrl_1__elem) val() int {rt.P("fixture.go:301:31 flowNum_ctrl_1__elem.val")
	return int(n)
}

func ctrl_1__elem() {rt.P("fixture.go:305:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__elem(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_1__ref int

func (n flowNum_ctrl_1__ref) val() int {rt.P("fixture.go:319:30 flowNum_ctrl_1__ref.val")
	return int(n)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:323:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:327:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__ref(x)
	r := n.val()
	sink(r)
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
