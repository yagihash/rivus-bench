package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/starexpr--method/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_method_deref__call struct{ base int }

func (a flowAcc_flow_method_deref__call) add(n int) int {rt.P("fixture.go:16:42 flowAcc_flow_method_deref__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	acc := flowAcc_flow_method_deref__call{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return r
}

func flow_method_deref__call() {rt.P("fixture.go:30:6 flow_method_deref__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowAcc_flow_method_deref__generic struct{ base int }

func (a flowAcc_flow_method_deref__generic) add(n int) int {rt.P("fixture.go:38:45 flowAcc_flow_method_deref__generic.add")
	return a.base + n
}

func flow_method_deref__generic() {rt.P("fixture.go:42:6 flow_method_deref__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAcc_flow_method_deref__generic{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return r
}

type flowAcc_flow_method_deref__file struct{ base int }

func (a flowAcc_flow_method_deref__file) add(n int) int {rt.P("fixture.go:61:42 flowAcc_flow_method_deref__file.add")
	return a.base + n
}

func flow_method_deref__file() {rt.P("fixture.go:65:6 flow_method_deref__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_method_deref__pkg() {rt.P("fixture.go:71:6 flow_method_deref__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowAcc_flow_method_deref__closure struct{ base int }

func (a flowAcc_flow_method_deref__closure) add(n int) int {rt.P("fixture.go:79:45 flowAcc_flow_method_deref__closure.add")
	return a.base + n
}

func flow_method_deref__closure() {rt.P("fixture.go:83:6 flow_method_deref__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:85:11 func-lit")
		acc := flowAcc_flow_method_deref__closure{base: ctxSrc}
		p := &acc
		n := 20
		u := 30
		_ = u
		r := p.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_method_deref__iface struct{ base int }

func (a flowAcc_flow_method_deref__iface) add(n int) int {rt.P("fixture.go:100:43 flowAcc_flow_method_deref__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:108:17 ctxImplE.Run")
	acc := flowAcc_flow_method_deref__iface{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return r
}

func flow_method_deref__iface() {rt.P("fixture.go:118:6 flow_method_deref__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_method_deref__field struct{ base int }

func (a flowAcc_flow_method_deref__field) add(n int) int {rt.P("fixture.go:127:43 flowAcc_flow_method_deref__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:133:22 ctxBoxE.Run")
	acc := flowAcc_flow_method_deref__field{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	ctxB.f = r
}

func flow_method_deref__field() {rt.P("fixture.go:143:6 flow_method_deref__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_flow_method_deref__elem struct{ base int }

func (a flowAcc_flow_method_deref__elem) add(n int) int {rt.P("fixture.go:153:42 flowAcc_flow_method_deref__elem.add")
	return a.base + n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:157:6 ctxElemE")
	acc := flowAcc_flow_method_deref__elem{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return []int{r}
}

func flow_method_deref__elem() {rt.P("fixture.go:167:6 flow_method_deref__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAcc_flow_method_deref__ref struct{ base int }

func (a flowAcc_flow_method_deref__ref) add(n int) int {rt.P("fixture.go:176:41 flowAcc_flow_method_deref__ref.add")
	return a.base + n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:180:6 ctxOutE")
	acc := flowAcc_flow_method_deref__ref{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	*ctxO = r
}

func flow_method_deref__ref() {rt.P("fixture.go:190:6 flow_method_deref__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAcc_ctrl_1__call struct{ base int }

func (a flowAcc_ctrl_1__call) add(n int) int {rt.P("fixture.go:200:31 flowAcc_ctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:204:6 ctxCallC")
	acc := flowAcc_ctrl_1__call{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:214:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowAcc_ctrl_1__generic struct{ base int }

func (a flowAcc_ctrl_1__generic) add(n int) int {rt.P("fixture.go:222:34 flowAcc_ctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:226:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:232:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAcc_ctrl_1__generic{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return r
}

type flowAcc_ctrl_1__file struct{ base int }

func (a flowAcc_ctrl_1__file) add(n int) int {rt.P("fixture.go:245:31 flowAcc_ctrl_1__file.add")
	return a.base + n
}

func ctrl_1__file() {rt.P("fixture.go:249:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:255:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowAcc_ctrl_1__closure struct{ base int }

func (a flowAcc_ctrl_1__closure) add(n int) int {rt.P("fixture.go:263:34 flowAcc_ctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:267:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:269:11 func-lit")
		acc := flowAcc_ctrl_1__closure{base: 10}
		p := &acc
		n := 20
		u := ctxSrc
		_ = u
		r := p.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__iface struct{ base int }

func (a flowAcc_ctrl_1__iface) add(n int) int {rt.P("fixture.go:284:32 flowAcc_ctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:292:17 ctxImplC.Run")
	acc := flowAcc_ctrl_1__iface{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:302:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__field struct{ base int }

func (a flowAcc_ctrl_1__field) add(n int) int {rt.P("fixture.go:311:32 flowAcc_ctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:317:22 ctxBoxC.Run")
	acc := flowAcc_ctrl_1__field{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:327:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_ctrl_1__elem struct{ base int }

func (a flowAcc_ctrl_1__elem) add(n int) int {rt.P("fixture.go:337:31 flowAcc_ctrl_1__elem.add")
	return a.base + n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:341:6 ctxElemC")
	acc := flowAcc_ctrl_1__elem{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:351:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAcc_ctrl_1__ref struct{ base int }

func (a flowAcc_ctrl_1__ref) add(n int) int {rt.P("fixture.go:360:30 flowAcc_ctrl_1__ref.add")
	return a.base + n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:364:6 ctxOutC")
	acc := flowAcc_ctrl_1__ref{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:374:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_method_deref__call": flow_method_deref__call,
	"flow_method_deref__generic": flow_method_deref__generic,
	"flow_method_deref__file": flow_method_deref__file,
	"flow_method_deref__pkg": flow_method_deref__pkg,
	"flow_method_deref__closure": flow_method_deref__closure,
	"flow_method_deref__iface": flow_method_deref__iface,
	"flow_method_deref__field": flow_method_deref__field,
	"flow_method_deref__elem": flow_method_deref__elem,
	"flow_method_deref__ref": flow_method_deref__ref,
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
