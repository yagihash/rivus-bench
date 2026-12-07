package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum_flow_defined_receiver__call int

func (n flowNum_flow_defined_receiver__call) val() int {rt.P("fixture.go:15:46 flowNum_flow_defined_receiver__call.val")
	return int(n)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__call(x)
	r := n.val()
	sink(r)
}

func flow_defined_receiver__call() {rt.P("fixture.go:28:6 flow_defined_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowNum_flow_defined_receiver__generic int

func (n flowNum_flow_defined_receiver__generic) val() int {rt.P("fixture.go:35:49 flowNum_flow_defined_receiver__generic.val")
	return int(n)
}

func flow_defined_receiver__generic() {rt.P("fixture.go:39:6 flow_defined_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__generic(x)
	r := n.val()
	sink(r)
}

type flowNum_flow_defined_receiver__closure int

func (n flowNum_flow_defined_receiver__closure) val() int {rt.P("fixture.go:56:49 flowNum_flow_defined_receiver__closure.val")
	return int(n)
}

func flow_defined_receiver__closure() {rt.P("fixture.go:60:6 flow_defined_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:62:11 func-lit")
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

func (n flowNum_flow_defined_receiver__iface) val() int {rt.P("fixture.go:75:47 flowNum_flow_defined_receiver__iface.val")
	return int(n)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:83:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__iface(x)
	r := n.val()
	sink(r)
}

func flow_defined_receiver__iface() {rt.P("fixture.go:92:6 flow_defined_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowNum_flow_defined_receiver__field int

func (n flowNum_flow_defined_receiver__field) val() int {rt.P("fixture.go:100:47 flowNum_flow_defined_receiver__field.val")
	return int(n)
}

type ctxBoxE struct{ f int }

func flow_defined_receiver__field() {rt.P("fixture.go:106:6 flow_defined_receiver__field")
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

func (n flowNum_flow_defined_receiver__elem) val() int {rt.P("fixture.go:121:46 flowNum_flow_defined_receiver__elem.val")
	return int(n)
}

func flow_defined_receiver__elem() {rt.P("fixture.go:125:6 flow_defined_receiver__elem")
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

func (n flowNum_flow_defined_receiver__ref) val() int {rt.P("fixture.go:139:45 flowNum_flow_defined_receiver__ref.val")
	return int(n)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:143:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defined_receiver__ref() {rt.P("fixture.go:147:6 flow_defined_receiver__ref")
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

func (n flowNum_ctrl_1__call) val() int {rt.P("fixture.go:162:31 flowNum_ctrl_1__call.val")
	return int(n)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:166:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__call(x)
	r := n.val()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:175:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowNum_ctrl_1__generic int

func (n flowNum_ctrl_1__generic) val() int {rt.P("fixture.go:182:34 flowNum_ctrl_1__generic.val")
	return int(n)
}

func ctrl_1__generic() {rt.P("fixture.go:186:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:191:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__generic(x)
	r := n.val()
	sink(r)
}

type flowNum_ctrl_1__closure int

func (n flowNum_ctrl_1__closure) val() int {rt.P("fixture.go:203:34 flowNum_ctrl_1__closure.val")
	return int(n)
}

func ctrl_1__closure() {rt.P("fixture.go:207:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:209:11 func-lit")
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

func (n flowNum_ctrl_1__iface) val() int {rt.P("fixture.go:222:32 flowNum_ctrl_1__iface.val")
	return int(n)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:230:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__iface(x)
	r := n.val()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowNum_ctrl_1__field int

func (n flowNum_ctrl_1__field) val() int {rt.P("fixture.go:247:32 flowNum_ctrl_1__field.val")
	return int(n)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:253:6 ctrl_1__field")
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

func (n flowNum_ctrl_1__elem) val() int {rt.P("fixture.go:268:31 flowNum_ctrl_1__elem.val")
	return int(n)
}

func ctrl_1__elem() {rt.P("fixture.go:272:6 ctrl_1__elem")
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

func (n flowNum_ctrl_1__ref) val() int {rt.P("fixture.go:286:30 flowNum_ctrl_1__ref.val")
	return int(n)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:290:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:294:6 ctrl_1__ref")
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
	"flow_defined_receiver__closure": flow_defined_receiver__closure,
	"flow_defined_receiver__iface": flow_defined_receiver__iface,
	"flow_defined_receiver__field": flow_defined_receiver__field,
	"flow_defined_receiver__elem": flow_defined_receiver__elem,
	"flow_defined_receiver__ref": flow_defined_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
